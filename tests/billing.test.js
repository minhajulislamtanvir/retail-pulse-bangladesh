// RetailPulse billing logic tests — run: node tests/billing.test.js
const fs=require('fs'),vm=require('vm'),assert=require('assert'),path=require('path');
const root=path.join(__dirname,'..');
const admin=fs.readFileSync(path.join(root,'admin.html'),'utf8');
const sales=fs.readFileSync(path.join(root,'sales.html'),'utf8');
function seg(src,a,b){const i=src.indexOf(a),j=src.indexOf(b,i);assert(i>=0&&j>i,a);return src.slice(i,j);}
let pass=0;function t(name,fn){fn();pass++;console.log('ok -',name);}
// Admin helpers + barcode/QR
const ctx={console,DB:{products:[],settings:{},shops:[{name:'Main'},{name:'Floor 2'}]},
 shopNames:()=>[ 'Main','Floor 2'],esc:s=>String(s),session:{name:'Admin'}};
vm.createContext(ctx);
vm.runInContext(seg(admin,'function productByName','/* ---------- Toast'),ctx);
vm.runInContext(seg(admin,'/* Real Code 128','function showLabel'),ctx);
t('weighted average cost',()=>{assert.strictEqual(ctx.weightedAvgCost(10,100,10,120),110);
 assert.strictEqual(ctx.weightedAvgCost(0,0,5,50),50);});
t('applyPurchase updates stock/cost/shop',()=>{const p={id:'p1',name:'Pen',stock:10,cost:100,shop:'Main'};
 ctx.applyPurchase(p,10,120,'Sup');assert.strictEqual(p.stock,20);assert.strictEqual(p.cost,110);
 assert.strictEqual(p.stockByShop.Main,20);});
t('transfer moves stock, blocks oversell/same shop',()=>{const p={id:'p1',name:'Pen',stock:20,shop:'Main',stockByShop:{Main:20}};
 assert.strictEqual(ctx.transferStock(p,5,'Main','Floor 2'),'');
 assert.strictEqual(p.stockByShop.Main,15);assert.strictEqual(p.stockByShop['Floor 2'],5);
 assert.strictEqual(p.stock,20);
 assert.ok(ctx.transferStock(p,99,'Main','Floor 2'));
 assert.ok(ctx.transferStock(p,1,'Main','Main'));
 assert.ok(ctx.transferStock(p,-1,'Main','Floor 2'));});
t('product validation negative/duplicate',()=>{ctx.DB.products=[{id:'a',name:'Pen',shop:'Main'}];
 assert.ok(ctx.validProductData({name:'Pen',shop:'Main',cost:1,sell:2,stock:1},null));
 assert.ok(ctx.validProductData({name:'X',shop:'Main',cost:-1,sell:2,stock:1},null));
 assert.strictEqual(ctx.validProductData({name:'Pen',shop:'Floor 2',cost:1,sell:2,stock:1},null),'');});
t('Code128 values checksum + svg',()=>{const v=ctx.code128Values('88011001');
 assert.strictEqual(v[0],105);assert.strictEqual(v[v.length-1],106);
 let sum=v[0];for(let i=1;i<v.length-2;i++)sum+=v[i]*i;
 assert.strictEqual(v[v.length-2],sum%103);
 assert.ok(ctx.barcodeSVG('88011001').includes('<rect'));});
t('real QR svg',()=>{const svg=ctx.qrSVG('RP-1001|Pen|10',132);
 assert.ok((svg.match(/<rect/g)||[]).length>100);});
// Sales helpers
const sctx={console,session:null,refreshDB:()=>{},
 productsRaw:()=>[{id:'1',name:'Pen',code:'PEN-1',category:'Stationery',stock:10},
  {id:'2',name:'Pencil',code:'PEN-2',category:'Stationery',stock:5},
  {id:'3',name:'Paper A4',code:'PAP-1',category:'Stationery',stock:0},
  {id:'4',name:'Rice',code:'GRC-1',category:'Grocery',stock:9}],
 normProduct:p=>p};
vm.createContext(sctx);
vm.runInContext(seg(sales,'function bdDate','function productsRaw').split('\n').filter(l=>/bdDate|hashPw|pwOk/.test(l)).join('\n'),sctx);
vm.runInContext('function isExpired(p){return false;}\n'+seg(sales,'function searchProducts','function renderDropdown'),sctx);
t('search p = related all, in-stock first',()=>{const r=sctx.searchProducts('p').map(x=>x.name);
 assert.ok(r.includes('Pen')&&r.includes('Pencil')&&r.includes('Paper A4'));
 assert.ok(r.indexOf('Paper A4')>r.indexOf('Pen'));});
t('search Banglish alias kolom',()=>{assert.ok(sctx.searchProducts('kolom').some(x=>x.name==='Pen'));});
t('BD date at UTC evening = next Dhaka day',()=>{
 assert.strictEqual(sctx.bdDate(new Date('2026-12-29T20:00:00Z')),'2026-12-30');});
t('password hash + plain migration',()=>{const h=sctx.hashPw('secret');
 assert.ok(h.startsWith('rp1$'));assert.ok(sctx.pwOk('secret',h));
 assert.ok(!sctx.pwOk('wrong',h));assert.ok(sctx.pwOk('old','old'));});
console.log(pass+' tests passed');
