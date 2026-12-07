import math
C=512
def pt(a,r):  # angle deg, screen coords, 0=right, positive=clockwise(down)
    t=math.radians(a); return (C+r*math.cos(t), C+r*math.sin(t))
R=255
s=pt(-42,R); e=pt(0,R)
bar_end=(C+40,C)
defs='''
<linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
 <stop offset="0" stop-color="#7C3AED"/><stop offset=".5" stop-color="#4F46E5"/><stop offset="1" stop-color="#06B6D4"/></linearGradient>
<radialGradient id="hl" cx=".25" cy=".05" r=".9"><stop offset="0" stop-color="#fff" stop-opacity=".35"/><stop offset=".6" stop-color="#fff" stop-opacity="0"/></radialGradient>
<radialGradient id="glow" cx=".5" cy=".5" r=".5"><stop offset="0" stop-color="#A5F3FC" stop-opacity=".55"/><stop offset="1" stop-color="#A5F3FC" stop-opacity="0"/></radialGradient>
<linearGradient id="g" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#ffffff"/><stop offset="1" stop-color="#E0E7FF"/></linearGradient>
<radialGradient id="acc" cx=".35" cy=".3" r=".8"><stop offset="0" stop-color="#FEF9C3"/><stop offset=".55" stop-color="#FACC15"/><stop offset="1" stop-color="#F97316"/></radialGradient>
<linearGradient id="nd" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#8B5CF6"/><stop offset="1" stop-color="#06B6D4"/></linearGradient>
<filter id="sh" x="-20%" y="-20%" width="140%" height="140%"><feDropShadow dx="0" dy="14" stdDeviation="18" flood-color="#1E1B4B" flood-opacity=".45"/></filter>
'''
nodes=[s,pt(-135,R),pt(100,R)]
def mark():
    o='<g filter="url(#sh)">'
    # mesh lines through accent
    for n in nodes:
        o+=f'<line x1="{n[0]:.1f}" y1="{n[1]:.1f}" x2="{bar_end[0]}" y2="{bar_end[1]}" stroke="#fff" stroke-opacity=".45" stroke-width="16" stroke-linecap="round"/>'
    o+=f'<path d="M{s[0]:.1f} {s[1]:.1f} A{R} {R} 0 1 0 {e[0]:.1f} {e[1]:.1f} L{bar_end[0]} {bar_end[1]}" fill="none" stroke="url(#g)" stroke-width="96" stroke-linecap="round" stroke-linejoin="round"/>'
    for n in nodes:
        o+=f'<circle cx="{n[0]:.1f}" cy="{n[1]:.1f}" r="64" fill="#fff"/><circle cx="{n[0]:.1f}" cy="{n[1]:.1f}" r="30" fill="url(#nd)"/>'
    o+=f'<circle cx="{bar_end[0]}" cy="{bar_end[1]}" r="150" fill="url(#glow)"/>'
    o+=f'<circle cx="{bar_end[0]}" cy="{bar_end[1]}" r="78" fill="url(#acc)" stroke="#fff" stroke-width="16"/>'
    o+='</g>'
    return o
def svg(body,size=1024): return f'<svg xmlns="http://www.w3.org/2000/svg" width="{size}" height="{size}" viewBox="0 0 1024 1024"><defs>{defs}</defs>{body}</svg>'
tile='<rect x="40" y="40" width="944" height="944" rx="230" fill="url(#bg)"/><rect x="40" y="40" width="944" height="944" rx="230" fill="url(#hl)"/>'
open('gundil.svg','w').write(svg(tile+f'<g transform="translate(512 512) scale(1.0) translate(-512 -512)">{mark()}</g>'))
# adaptive: full-bleed bg, fg scaled into 66% safe zone (mark spans ~ 2*(R+70)=650 -> want <= ~600 of 1024)
open('bg.svg','w').write(svg('<rect width="1024" height="1024" fill="url(#bg)"/><rect width="1024" height="1024" fill="url(#hl)"/>'))
open('fg.svg','w').write(svg(f'<g transform="translate(512 512) scale(.86) translate(-512 -512)">{mark()}</g>'))
