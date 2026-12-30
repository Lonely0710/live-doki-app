#!/usr/bin/env node
// Reuse the original studio face and round paws. Only the folder is new.
const fs = require('node:fs')
const path = require('node:path')
const { execFileSync } = require('node:child_process')
const root = path.resolve(__dirname, '..')
const studio = path.join(root, 'exports/LiveDoki-Icon-Studio/src')
const { group } = require(path.join(studio, 'empty-scenes.cjs'))
const read = name => fs.readFileSync(path.join(studio, name), 'utf8')
const mascot = read('mascot.svg')
const figure = read('headphone-figure.svg')
const gradients = figure.split('<defs>')[1].split('</defs>')[0].replace(/<filter[\s\S]*?<\/filter>/g, '')
const body = group(figure, '栗子君').replace(/ filter="url\(#[^)]+\)"/g, '')
const washes = mascot.match(/<linearGradient[^>]+id="wash[34]"[\s\S]*?<\/linearGradient>/g).join('')
function paw(side, x, y) {
  const center = side === 'L' ? '-265 -393' : '-434 -400'
  return `<g transform="translate(${x} ${y}) scale(.37) translate(${center})">${group(mascot, 'Paw-' + side)}</g>`
}
const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="112" height="96" viewBox="0 0 112 96" fill="none">
 <defs>
   ${gradients}${washes}
   <linearGradient id="back" x2="0" y2="1"><stop stop-color="#FFAD51"/><stop offset="1" stop-color="#CB4A28"/></linearGradient>
   <linearGradient id="front" x2="0" y2="1"><stop stop-color="#FF9163"/><stop offset="1" stop-color="#ED583B"/></linearGradient>
   <clipPath id="opening"><rect width="112" height="66"/></clipPath>
 </defs>
 <path d="M5 82V32Q5 24 14 24H34Q39 24 43 29L50 36H99Q107 36 107 44V82Q107 91 98 91H14Q5 91 5 82Z" fill="url(#back)" stroke="#CC5A32" stroke-width="2.5"/>
 <rect x="10" y="42" width="92" height="40" rx="7" fill="#FFF6D7"/>
 <g clip-path="url(#opening)">
    <g transform="translate(55 40) rotate(-6) scale(.105) rotate(-5.45) translate(-512 -520)">${body}</g>
 </g>
 <path d="M3 68Q2 60 11 60H55Q60 60 64 57L69 53Q72 51 77 51H101Q110 51 109 59L106 82Q105 92 96 92H16Q7 92 6 83Z" fill="url(#front)" stroke="#C9492E" stroke-width="2.5"/>
 <path d="M6 68Q5 63 12 63H55Q61 63 66 59L71 55Q73 54 77 54H100Q107 54 106 60" stroke="#FFC7A3" stroke-width="3" stroke-linecap="round"/>
 ${paw('L', 30, 62)}${paw('R', 83, 55)}
 <rect x="19" y="76" width="30" height="6" rx="3" fill="#FFF4E5"/>
</svg>`
const out = path.join(root, 'internal/views/uniguri-folder.png')
execFileSync('rsvg-convert', ['-z','2','-o',out], { input:svg })
