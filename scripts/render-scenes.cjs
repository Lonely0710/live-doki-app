// Offline artwork export. Set NODE_PATH to a playwright-core installation and
// optionally CHROME to a Chromium executable. The application uses neither.
const {chromium} = require('playwright-core')
const fs = require('node:fs')
const path = require('node:path')
const folder = path.resolve(__dirname, '../internal/views/scenes')
const studio = path.resolve(__dirname, '../exports/LiveDoki-Icon-Studio')

// Preserve SVG paint order. Adjacent siblings with the same animation can
// share a single transparent bitmap. Store the motion, not 162 full frames.
async function split(svg) {
  document.body.innerHTML = svg
  const root = document.querySelector('svg')
  root.setAttribute('width',360)
  root.setAttribute('height',262)
  const animations = root.getAnimations({subtree:true})
  for (const a of animations) a.pause()
  const targets = new Set(animations.map(a => a.effect.target))
  const parents = new Set()
  for (const t of targets) for(let p=t.parentNode; p && p!==root; p=p.parentNode) parents.add(p)
  const layers = []
  function visit(group, motion) {
    let batch = []
    function flush() {
      if (batch.length) layers.push({batch,motion})
      batch = []
    }
    for (const node of group.children) {
      if (['style','defs','title','desc','clipPath'].includes(node.localName)) continue
      const next = targets.has(node) ? [...motion,node] : motion
      if (parents.has(node)) {
        flush()
        visit(node,next)
      } else if (next !== motion) {
        flush()
        layers.push({batch:[node],motion:next})
      } else batch.push(node)
    }
    flush()
  }
  visit(root,[])
  const samples = new Map()
  for (const t of targets) samples.set(t,[])
  for(let i=0;i<162;i++){
    for(const a of animations) a.currentTime = i * 1000/30
    for(const t of targets) samples.get(t).push([t.getCTM(),Number(getComputedStyle(t).opacity)])
  }
  for(const a of animations) a.cancel()
  const style = document.createElementNS(root.namespaceURI,'style')
  style.textContent = '* { animation: none !important }'
  root.append(style)
  const output = []
  for(const {batch,motion} of layers){
    const part = root.cloneNode(false)
    for(const def of root.querySelectorAll(':scope > defs,:scope > style')) part.append(def.cloneNode(true))
    let subtree = batch.map(n=>n.cloneNode(true))
    for(let parent=batch[0].parentNode; parent!==root; parent=parent.parentNode){
      const wrap=parent.cloneNode(false)
      wrap.append(...subtree)
      subtree=[wrap]
    }
    part.append(...subtree)
    for(const use of part.querySelectorAll('use[href]')){
      const id = use.getAttribute('href')
      if (!part.querySelector(id)) part.querySelector('defs').append(root.querySelector(id).cloneNode(true))
    }
    part.setAttribute('width',540)
    part.setAttribute('height',393)
    const picture = new Image()
    picture.src = URL.createObjectURL(new Blob([new XMLSerializer().serializeToString(part)],{type:'image/svg+xml'}))
    await picture.decode()
    const canvas=document.createElement('canvas')
    canvas.width=540; canvas.height=393
    const ctx=canvas.getContext('2d')
    ctx.drawImage(picture,0,0)
    URL.revokeObjectURL(picture.src)
    const pixels=ctx.getImageData(0,0,540,393).data
    let x=540,y=393,right=0,bottom=0
    for(let j=0;j<393;j++) for(let i=0;i<540;i++) if(pixels[(j*540+i)*4+3]){
      x=Math.min(i,x); y=Math.min(j,y)
      right=Math.max(right,i+1); bottom=Math.max(bottom,j+1)
    }
    if(right<=x) continue
    const crop=document.createElement('canvas')
    crop.width=right-x; crop.height=bottom-y
    crop.getContext('2d').drawImage(canvas,-x,-y)
    const key=motion.at(-1), frames=[]
    if(key) {
      const base=key.getCTM().inverse(), center=new DOMPoint((right+x)/3,(bottom+y)/3)
      for(const [index,[pose]] of samples.get(key).entries()){
        const m=pose.multiply(base), point=center.matrixTransform(m)
        const sx=Math.hypot(m.a,m.b), sy=(m.a*m.d-m.b*m.c)/sx
        const alpha=motion.reduce((v,t)=>v*samples.get(t)[index][1],1)
        frames.push([point.x-center.x,point.y-center.y,Math.atan2(m.b,m.a)*180/Math.PI,sx,sy,alpha].map(v=>+v.toFixed(4)))
      }
      if(frames.every(row=>row.every((v,i)=>v===frames[0][i]))) frames.length=0
    }
    output.push({x,y,w:crop.width,h:crop.height,frames,png:crop.toDataURL().split(',')[1]})
  }
  return output
}
async function main(){
  const browser = await chromium.launch({executablePath:process.env.CHROME || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',args:['--disable-background-networking','--no-first-run']})
  try {
    const page=await browser.newPage({offline:true,reducedMotion:'no-preference'})
    const all={}
    for(const name of ['empty-list','no-results','day-empty','empty-artist','map-empty','pref-empty']){
      const svg = fs.readFileSync(path.join(studio,'empty-states',name+'.svg'),'utf8')
      const layers = await page.evaluate(split,svg)
      all[name] = layers.map(({png,...data},i)=>{
        fs.writeFileSync(path.join(folder, name+'-'+i+'.png'),Buffer.from(png,'base64'))
        return data
      })
      console.log(name, layers.length, 'layers')
    }
    fs.writeFileSync(path.join(folder,'motion.json'),JSON.stringify(all)+'\n')
  } finally {await browser.close()}
}
main().catch(e=>{ console.error(e); process.exitCode=1 })
