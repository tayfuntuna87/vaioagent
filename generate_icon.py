from PIL import Image, ImageDraw, ImageFilter
n=1024
mask=Image.new("L",(n,n));d=ImageDraw.Draw(mask)
d.rounded_rectangle((32,32,992,992),radius=235,fill=255)
bg=Image.new("RGBA",(n,n),(0,0,0,0))
pix=bg.load()
for y in range(n):
 for x in range(n):
  t=(x+y)/(2*n);pix[x,y]=(int(30-16*t),int(27-15*t),int(44-18*t),mask.getpixel((x,y)))
v=Image.new("L",(n,n));d=ImageDraw.Draw(v)
d.polygon([(145,292),(345,292),(512,635),(681,292),(879,292),(611,747),(413,747)],fill=255)
glow=v.filter(ImageFilter.GaussianBlur(36))
layer=Image.new("RGBA",(n,n),(176,115,255,0));layer.putalpha(glow.point(lambda x:int(x*.28)))
bg=Image.alpha_composite(bg,layer)
fill=Image.new("RGBA",(n,n));p=fill.load()
for y in range(280,760):
 for x in range(140,885):
  t=(x+y-425)/1210;p[x,y]=(int(233-67*t),int(206-92*t),255,v.getpixel((x,y)))
bg=Image.alpha_composite(bg,fill)
bg.resize((256,256),Image.Resampling.LANCZOS).save("vaio-icon.png")
bg.save("vaio.ico",sizes=[(16,16),(24,24),(32,32),(48,48),(64,64),(128,128),(256,256)])
