// Test-only HTTP fixture for the existing Go handler contract. Never imported by the application.
import { createServer } from 'node:http'
const parts = new Intl.DateTimeFormat('en-CA',{timeZone:'America/Sao_Paulo',year:'numeric',month:'2-digit',day:'2-digit'}).formatToParts(new Date())
const part = name => parts.find(p=>p.type===name).value
export const today = `${part('year')}-${part('month')}-${part('day')}`
const category = (slug,label,group_key) => ({id:1,slug,label,group_key,rule_type:'fixture-only-private',rule_value:'fixture-only-answer'})
const rows = [category('south-america','América do Sul','continent'),category('portuguese','Português é idioma oficial','language'),category('north-hemisphere','Hemisfério Norte','latitude')]
const columns = [category('has-coast','Possui litoral','coast'),category('right-driving','Dirige pela direita','driving-side'),category('population-under-10m','Menos de 10 milhões de habitantes','population')]
let calls = [], config = {}
const server = createServer(async (req,res) => {
  let raw = ''; for await (const chunk of req) raw += chunk
  const path = new URL(req.url,'http://localhost').pathname
  const reply = (status,body) => {res.writeHead(status,{'content-type':'application/json','set-cookie':'fixture-upstream-only=1'});res.end(JSON.stringify(body))}
  if (path === '/__test/reset') {calls=[];config={};return reply(200,{})}
  if (path === '/__test/calls') return reply(200,calls)
  if (path === '/__test/config') {config=JSON.parse(raw||'{}');return reply(200,{})}
  const body = raw ? JSON.parse(raw) : null
  calls.push({path,method:req.method,body,cookie:req.headers.cookie,authorization:req.headers.authorization})
  if (path === '/health/live') return reply(200,{status:'alive',private:'fixture-only-internal'})
  if (path.endsWith('/dates')) return reply(200,{game_mode:'geography',dates:[today,'2000-01-01','2999-01-01']})
  if (path.endsWith('/validate')) {
    if(config.failValidation) return reply(500,{error:'postgres://fixture-only-secret'})
    if(!Array.isArray(body?.matrix)||body.matrix.flat().some(id=>!/^[A-Z]{3}$/.test(id))) return reply(400,{error:'bad matrix'})
    return reply(200,{won:body.matrix.flat().every(id=>id!=='AFG')})
  }
  if (path.endsWith('/guesses')) {
    if(config.failGuess) return reply(500,{error:'fixture-only-secret'})
    return reply(200,{correct:body.country_id!=='AFG'})
  }
  if (/^\/boards\/geography\/(today|\d{4}-\d{2}-\d{2})$/.test(path)) {
    const date=path.endsWith('/today')?today:path.split('/').at(-1)
    if(config.noBoard || ![today,'2000-01-01'].includes(date)) return reply(404,{error:'fixture-only-secret'})
    const rowClues=date==='2000-01-01'?[category('europe','Europa','continent'),...rows.slice(1)]:rows
    return reply(200,{id:12,game_mode:'geography',play_date:date+'T00:00:00Z',rows:rowClues,columns,created_at:'private',candidates:['fixture-only-answer']})
  }
  reply(404,{error:'not found'})
})
server.listen(8080,'127.0.0.1',()=>console.log('Test-only backend fixture listening on 127.0.0.1:8080'))
