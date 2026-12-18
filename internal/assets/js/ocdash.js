var OC_I18N={
 ru:{badCfg:'битый data-ocdash',noCells:'нет ячеек с bind',noChart:'график недоступен',bridge:'bridge недоступен (ocwidgets.callTool)',noSrc:'sources пустые',loading:'загрузка…',timeout:'fetch_json: таймаут 5с (хост не ответил)',notFound:'не найден',updated:'обновлено ',noMatch:T.noMatch},
 en:{badCfg:'invalid data-ocdash',noCells:'no cells with bind',noChart:'chart unavailable',bridge:'bridge unavailable (ocwidgets.callTool)',noSrc:'sources are empty',loading:'loading…',timeout:'fetch_json: timeout 5s (host did not answer)',notFound:'not found',updated:'updated ',noMatch:'data arrived but jsonpath matched nothing'}
};
var __L=function(){return (window.__OC_LANG__==='ru')?'ru':'en'};
document.addEventListener('alpine:init',()=>{Alpine.data('ocdash',()=>({init(){
 var T=OC_I18N[__L()];
 var root=this.$el;
 var box=(root.parentElement||root).querySelector('[data-livestat]');
 var stat=function(t){if(box){box.textContent=t;
  parent.postMessage({type:"ocwidgets:resize",height:Math.ceil(document.documentElement.scrollHeight),width:Math.ceil(document.documentElement.scrollWidth)},"*")}};
 var cfg={};try{cfg=JSON.parse(root.getAttribute('data-ocdash')||'{}')}catch(e){stat(T.badCfg);return}
 var els=[].slice.call(root.querySelectorAll('[data-bind]'));
 if(!els.length){stat(T.noCells);return}
 var fmt=function(v,f){if(v==null)return '—';if(typeof v==='string')return v;
  if(f&&typeof v==='number')return v.toFixed(+f||0);return String(v)};
 var jp=function(o,p){var s=String(p).replace(/^\$/,''),cur=[o];
  while(s.length){var c=s[0],n=[];
   if(c==='.'){s=s.slice(1);var i=s.search(/[.\[]/);if(i<0)i=s.length;var k=s.slice(0,i);s=s.slice(i);
    if(!k)return undefined;
    cur.forEach(function(v){if(v&&typeof v==='object'&&!Array.isArray(v)&&Object.prototype.hasOwnProperty.call(v,k))n.push(v[k])});}
   else if(c==='['){var e=s.indexOf(']');if(e<0)return undefined;var t=s.slice(1,e);s=s.slice(e+1);
    if(t==='*'){cur.forEach(function(v){if(Array.isArray(v))n=n.concat(v)});}
    else{var x=+t;cur.forEach(function(v){if(Array.isArray(v)&&x>=0&&x<v.length)n.push(v[x])});}}
   else return undefined;cur=n;if(!cur.length)return undefined;}
  return cur.length===1?cur[0]:cur};
 var hexA=function(h,a){var m=/^#?([\da-f]{2})([\da-f]{2})([\da-f]{2})$/i.exec(h);if(!m)return 'rgba(59,92,246,'+a+')';
  return 'rgba('+parseInt(m[1],16)+','+parseInt(m[2],16)+','+parseInt(m[3],16)+','+a+')'};
 var spark=function(box,vals,labels,color,unit){
  var cv=box.querySelector('canvas');if(!cv)return;
  if(typeof Chart==='undefined'){box.textContent=T.noChart;return}
  var dark=document.documentElement.getAttribute('data-theme')==='dark';
  var c=color||'#3b5cf6';
  var cfgD={type:'line',data:{labels:labels,datasets:[{data:vals,borderColor:c,backgroundColor:hexA(c,dark?.14:.1),
   borderWidth:2,tension:.25,pointRadius:0,pointHitRadius:14,pointHoverRadius:4.5,fill:true}]},
   options:{responsive:true,maintainAspectRatio:false,animation:{duration:300},
    plugins:{legend:{display:false},tooltip:{callbacks:{label:function(it){return ' '+it.parsed.y+(unit||'')}}}},
    scales:{x:{ticks:{color:dark?'#bbbbbb':'#3f3f3f',maxTicksLimit:8,font:{size:10}},grid:{display:false}},
     y:{ticks:{color:dark?'#bbbbbb':'#3f3f3f',maxTicksLimit:4,font:{size:10}},grid:{color:dark?'rgba(255,255,255,.09)':'rgba(0,0,0,.08)'}}}}};
  if(cv._ch){cv._ch.data=cfgD.data;cv._ch.update();return}
  cv._ch=new Chart(cv,cfgD);};
 var tbl=function(a,colsStr){if(!Array.isArray(a)||!a.length||typeof a[0]!=='object')return '';
  var cols=colsStr?colsStr.split(',').map(function(s){return s.trim()}).filter(Boolean):Object.keys(a[0]).sort();
  var esc=function(s){return String(s).replace(/[&<>]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;'}[c]})};
  return '<table><thead><tr>'+cols.map(function(c){return '<th>'+esc(c)+'</th>'}).join('')+'</tr></thead><tbody>'+
   a.map(function(r){return '<tr>'+cols.map(function(c){return '<td>'+esc(r[c]==null?'':r[c])+'</td>'}).join('')+'</tr>'}).join('')+'</tbody></table>'};
 var apply=function(el,v,labels){var b=JSON.parse(el.getAttribute('data-bind')),t=b.type||'card';
  if(t==='table'){el.innerHTML=tbl(v,b.cols);return}
  if(t==='sparkline'){spark(el,Array.isArray(v)?v:[v],Array.isArray(labels)?labels:[],b.color,b.unit);return}
  var txt=fmt(v,b.fmt)+(b.unit||'');
  if(t==='gauge'||t==='bar'){
   var num=typeof v==='number'?v:parseFloat(v),mx=+b.max||100;
   var pct=Number.isFinite(num)?Math.max(0,Math.min(100,num/mx*100)):0;
   if(t==='gauge'){var ring=el.closest('.oc-gauge-ring');if(ring)ring.style.setProperty('--oc-gauge',pct+'%');el.textContent=txt}
   else{var bar=el.parentElement&&el.parentElement.querySelector('i');if(bar)bar.style.width=pct+'%';el.textContent=txt}
   return}
  el.textContent=txt};
 var load=function(){
  if(!window.ocwidgets||!window.ocwidgets.callTool){stat(T.bridge);return}
  var names=Object.keys(cfg.sources||{});
  if(!names.length){stat(T.noSrc);return}
  stat(T.loading);
  var lastErr=null,done=false;
  setTimeout(function(){if(!done)stat(T.timeout)},5200);
  Promise.all(names.map(function(n){
   return window.ocwidgets.callTool('fetch_json',{url:cfg.sources[n]})
    .then(function(r){var c=r&&r.structuredContent;return c&&c.data},function(e){lastErr=(e&&e.message)||String(e);return null})
  })).then(function(vals){done=true;var ok=0;
   els.forEach(function(el){var b=JSON.parse(el.getAttribute('data-bind'));
    var i=names.indexOf(b.src),data=vals[i];if(data==null)return;
    try{var v=jp(data,b.path);
     if(v===undefined){el.textContent='∅';el.title=b.path+' '+T.notFound}
     else{var lb=b.labels?jp(data,b.labels):undefined;apply(el,v,lb);ok++}}catch(e){el.textContent='∅';el.title=String(e)}});
   if(ok)stat(T.updated+new Date().toLocaleTimeString());
   else stat(lastErr?('fetch_json: '+lastErr):T.noMatch);
  })};
 load();
 if(cfg.refresh>0)setInterval(load,cfg.refresh*1000);
}}))});
