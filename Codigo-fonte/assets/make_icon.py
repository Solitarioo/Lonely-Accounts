"""Build original artwork and a standard Windows PE icon resource."""
from PIL import Image, ImageDraw
import struct, pathlib, subprocess, io
p=pathlib.Path(__file__).parent
S=768
im=Image.new('RGBA',(S,S)); d=ImageDraw.Draw(im)
# Distinct brand mark: two separated account tiles around a vertical L.
d.rounded_rectangle((42,42,726,726),radius=156,fill='#152c30',outline='#466b6b',width=12)
d.rounded_rectangle((120,120,648,648),radius=118,fill='#223f42')
d.rounded_rectangle((179,172,420,410),radius=56,fill='#72d9ba')
d.rounded_rectangle((348,346,590,588),radius=56,fill='#467f7e')
d.rounded_rectangle((239,232,360,352),radius=29,fill='#223f42')
d.rounded_rectangle((408,406,530,528),radius=29,fill='#152c30')
# Small single dot, accent to suggest status.
d.ellipse((544,142,608,206),fill='#f4c77a')
base=im.resize((256,256),Image.Resampling.LANCZOS)
sizes=[16,32,48,256]
pngs=[]
for n in sizes:
 b=io.BytesIO();base.resize((n,n),Image.Resampling.LANCZOS).save(b,format='PNG');pngs.append(b.getvalue())
header=struct.pack('<HHH',0,1,len(sizes)); entries=b''; data=b''; group=header
for i,(n,b) in enumerate(zip(sizes,pngs)):
 w=n%256
 entries+=struct.pack('<BBBBHHII',w,w,0,0,1,32,len(b),6+16*len(sizes)+len(data))
 group+=struct.pack('<BBBBHHIH',w,w,0,0,1,32,len(b),i+1)
 data+=b
(p/'LonelyAccounts.ico').write_bytes(header+entries+data)
(p/'brand.png').write_bytes(pngs[-1])
for i,b in enumerate(pngs,1): (p/f'icon_{i}.bin').write_bytes(b)
(p/'group.bin').write_bytes(group)
a=['.section .rsrc,"dr"','.p2align 2','root:']
def directory(label, entries):
 if label!='root':a.append(label+':')
 a.extend(['.long 0,0','.short 0,0,0,'+str(len(entries))])
 for id,target,isdir in entries:
  a.append(f'.long {id}, ({target}-root)'+(' + 0x80000000' if isdir else ''))
directory('root',[(3,'icons',True),(14,'groups',True)])
directory('icons',[(i,'lang'+str(i),True) for i in range(1,5)])
directory('groups',[(1,'langgroup',True)])
for x in ['1','2','3','4','group']:directory('lang'+x,[(1033,'entry'+x,False)])
for x in ['1','2','3','4','group']:
 a+=['entry'+x+':','.rva data'+x,'.long end'+x+'-data'+x+',0,0']
for x in ['1','2','3','4','group']:
 file='group.bin' if x=='group' else 'icon_'+x+'.bin'
 a+=['.p2align 2','data'+x+':',f'.incbin "{file}"','end'+x+':']
(p/'icon_resource.s.txt').write_text('\n'.join(a)+'\n')
subprocess.run(['clang','--target=x86_64-w64-windows-gnu','-x','assembler','-c','icon_resource.s.txt','-o','icon_windows_amd64.syso'],cwd=p,check=True)
# Normalize section-relative relocations for Go's internal PE resource linker.
obj=p/'icon_windows_amd64.syso'
b=bytearray(obj.read_bytes())
_,nsec,_,symtab,nsyms,opt,_=struct.unpack_from('<HHIIIHH',b,0)
rootidx=None
for i in range(nsyms):
 off=symtab+18*i
 if bytes(b[off:off+8]).rstrip(b'\0')==b'root':rootidx=i;break
assert rootidx is not None
for i in range(nsec):
 o=20+opt+i*40
 if bytes(b[o:o+8]).rstrip(b'\0') != b'.rsrc':continue
 raw,rel=struct.unpack_from('<II',b,o+20)
 count=struct.unpack_from('<H',b,o+32)[0]
 for j in range(count):
  rr=rel+j*10
  off,sym,typ=struct.unpack_from('<IIH',b,rr)
  assert typ==3
  value=struct.unpack_from('<I',b,symtab+sym*18+8)[0]
  prior=struct.unpack_from('<I',b,raw+off)[0]
  struct.pack_into('<I',b,raw+off,prior+value)
  struct.pack_into('<I',b,rr+4,rootidx)
obj.write_bytes(b)
for x in ['1','2','3','4']:(p/f'icon_{x}.bin').unlink()
(p/'group.bin').unlink()
