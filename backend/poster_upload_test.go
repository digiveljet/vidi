package main

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// posterApp gives a test its own database with one title and its own posters folder.
func posterApp(t *testing.T) (itemID string) {
	t.Helper()
	useTestDB(t)
	if helsinki == nil {
		helsinki = time.UTC
	}
	initDB()
	if _, err := db.Exec(`INSERT INTO items (id, imdb_id, title) VALUES (7, 'tt-poster', 'Poster test')`); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := os.Mkdir("posters", 0o755); err != nil {
		t.Fatal(err)
	}
	return "7"
}

func uploadPosterBytes(id string, data []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("poster", "poster")
	part.Write(data)
	form.Close()
	r := httptest.NewRequest("POST", "/api/items/"+id+"/poster", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	handleItem(w, r)
	return w
}

func pngBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := range img.Pix {
		img.Pix[i] = uint8(i)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// pngHeaderOnly declares a size without carrying the pixels, as an image bomb does.
func pngHeaderOnly(width, height uint32) []byte {
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], width)
	binary.BigEndian.PutUint32(ihdr[4:], height)
	ihdr[8], ihdr[9] = 8, 6 // 8-bit RGBA
	out := []byte("\x89PNG\r\n\x1a\n")
	out = binary.BigEndian.AppendUint32(out, uint32(len(ihdr)))
	chunk := append([]byte("IHDR"), ihdr...)
	out = append(out, chunk...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(chunk))
}

func posterSize(t *testing.T, name string) (int, int) {
	t.Helper()
	f, err := os.Open(filepath.Join("posters", name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	config, err := jpeg.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	return config.Width, config.Height
}

func postersWritten(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("posters")
	if err != nil {
		t.Fatal(err)
	}
	return len(entries)
}

func TestPosterUploadResizes(t *testing.T) {
	id := posterApp(t)
	if w := uploadPosterBytes(id, pngBytes(t, 2400, 3600)); w.Code != 200 {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	if w, h := posterSize(t, "item-7-lg.jpg"); w != 1200 || h != 1800 {
		t.Errorf("large poster is %dx%d, want 1200x1800", w, h)
	}
	if w, h := posterSize(t, "item-7-sm.jpg"); w != 800 || h != 1200 {
		t.Errorf("small poster is %dx%d, want 800x1200", w, h)
	}
	var poster, small string
	db.QueryRow("SELECT poster, poster_sm FROM items WHERE id=7").Scan(&poster, &small)
	if poster != "/posters/item-7-lg.jpg" || small != "/posters/item-7-sm.jpg" {
		t.Errorf("stored paths: %q %q", poster, small)
	}
}

func TestPosterUploadKeepsSmallImagesAsTheyAre(t *testing.T) {
	id := posterApp(t)
	var buf bytes.Buffer
	img := image.NewGray(image.Rect(0, 0, 600, 900))
	img.SetGray(10, 10, color.Gray{Y: 200})
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	if w := uploadPosterBytes(id, buf.Bytes()); w.Code != 200 {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	for _, name := range []string{"item-7-lg.jpg", "item-7-sm.jpg"} {
		if w, h := posterSize(t, name); w != 600 || h != 900 {
			t.Errorf("%s is %dx%d, want 600x900", name, w, h)
		}
	}
}

func TestPosterUploadRejectsOversizedImagesBeforeDecoding(t *testing.T) {
	id := posterApp(t)
	for _, size := range [][2]uint32{
		{maxPosterSide + 1, 100},
		{100, maxPosterSide + 1},
		{8000, 8000},
		{60000, 60000},
		{1 << 31, 1 << 31},
		{0, 100},
	} {
		w := uploadPosterBytes(id, pngHeaderOnly(size[0], size[1]))
		if w.Code != http.StatusRequestEntityTooLarge && w.Code != 400 {
			t.Errorf("%dx%d: got %d %s", size[0], size[1], w.Code, w.Body)
		}
	}
	if n := postersWritten(t); n != 0 {
		t.Errorf("%d files written for rejected images", n)
	}
}

func TestPosterUploadRejectsLargeBodies(t *testing.T) {
	id := posterApp(t)
	if w := uploadPosterBytes(id, make([]byte, maxPosterBytes+(2<<20))); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized body: got %d %s", w.Code, w.Body)
	}
}

func TestPosterUploadNeedsAnExistingTitle(t *testing.T) {
	posterApp(t)
	data := pngBytes(t, 40, 60)
	for _, id := range []string{"8", "0", "-7", "7abc", "does-not-exist", "..", "7.0"} {
		if w := uploadPosterBytes(id, data); w.Code != 404 {
			t.Errorf("id %q: got %d %s", id, w.Code, w.Body)
		}
	}
	if n := postersWritten(t); n != 0 {
		t.Errorf("%d files written for titles that do not exist", n)
	}
}

func TestPosterUploadRejectsNonImages(t *testing.T) {
	id := posterApp(t)
	if w := uploadPosterBytes(id, []byte("<svg onload=alert(1)>")); w.Code != 400 {
		t.Errorf("non-image: got %d %s", w.Code, w.Body)
	}
	if n := postersWritten(t); n != 0 {
		t.Errorf("%d files written for a non-image", n)
	}
}
