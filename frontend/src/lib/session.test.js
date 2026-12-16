import test from 'node:test'
import assert from 'node:assert/strict'
import { installSessionFetchGuard } from './session.js'

function fixture(response) {
  const navigations = [], calls = []
  const scope = {
    location: { href: 'https://vidi.example.com/movie/deep?tab=notes&x=1#poster', origin: 'https://vidi.example.com', pathname: '/movie/deep', search: '?tab=notes&x=1', hash: '#poster', assign: path => navigations.push(path) },
    fetch: async (...args) => { calls.push(args); return response },
  }
  installSessionFetchGuard(scope)
  return { scope, navigations, calls }
}
for (const [name, response] of [
  ['unauthorized', new Response('{}', {status:401})],
  ['login HTML', new Response('<html>sign in</html>', {headers:{'content-type':'text/html; charset=utf-8'}})],
  ['XHTML login', new Response('<html/>', {headers:{'content-type':'application/xhtml+xml'}})],
  ['redirect', new Response(null, {status:302, headers:{location:'/login'}})],
  ['opaque redirect', {status:0, type:'opaqueredirect', headers:new Headers()}],
  ['followed redirect', {status:200, redirected:true, headers:new Headers()}],
]) {
  test(name + ' navigates to the current path/query once, without returning auth data', async () => {
    const {scope, navigations, calls} = fixture(response)
    for (let i=0;i<2;i++) await assert.rejects(scope.fetch('/api/items', {method:'POST', body:'{}'}), /Session expired/)
    assert.deepEqual(navigations, ['https://vidi.example.com/movie/deep?tab=notes&x=1#poster'])
    assert.equal(calls[0][1].redirect, 'manual')
    assert.equal(calls[0][1].method, 'POST')
    assert.equal(calls[0][1].body, '{}')
  })
}
test('navigation cannot turn a double-slash path into an offsite redirect', async () => {
  const { scope, navigations } = fixture(new Response('{}', { status: 401 }))
  scope.location.pathname = '//evil.example/deep'
  await assert.rejects(scope.fetch('/api/items'), /Session expired/)
  assert.deepEqual(navigations, ['https://vidi.example.com//evil.example/deep?tab=notes&x=1#poster'])
})

test('JSON, including ordinary API failures, is returned unchanged', async () => {
  for (const status of [200,400,403,500]) {
    const response=new Response('{"error":"normal API response"}', {status, headers:{'content-type':'application/json'}})
    const {scope,navigations}=fixture(response)
    assert.equal(await scope.fetch(new Request('https://vidi.example.com/api/items')),response)
    assert.deepEqual(navigations,[])
  }
})
test('external and non-API fetches retain their original behavior', async () => {
  const response=new Response('<html/>',{headers:{'content-type':'text/html'}})
  const {scope,navigations,calls}=fixture(response)
  for (const target of ['/assets/app.js','https://external.example/api/items']) {
    assert.equal(await scope.fetch(target),response)
  }
  assert.deepEqual(navigations,[])
  assert.equal(calls[0][1],undefined)
})
