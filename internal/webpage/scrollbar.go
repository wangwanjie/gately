package webpage

// scrollbarCSS 为登录页、错误页与导航面板共用的滚动条样式：颜色取页面的主色与次要文字色，随皮肤变化。
// 鼠标设备上用自绘滚动条，占据自己的位置，不浮在内容上；触屏与 Firefox 只能用标准属性指定颜色。
// 两套写法不能同时生效：设置 scrollbar-color 会让 Chrome 忽略 ::-webkit-scrollbar。与管理界面 style.css 保持一致。
const scrollbarCSS = `
:root{--sb:color-mix(in srgb,color-mix(in srgb,var(--brand) 45%,var(--muted)) 50%,transparent);--sb-h:color-mix(in srgb,color-mix(in srgb,var(--brand) 45%,var(--muted)) 80%,transparent)}
@media (hover:hover) and (pointer:fine){::-webkit-scrollbar{width:10px;height:10px}::-webkit-scrollbar-track,::-webkit-scrollbar-corner{background:transparent}::-webkit-scrollbar-thumb{min-width:32px;min-height:32px;border:2px solid transparent;border-radius:999px;background:var(--sb) padding-box}::-webkit-scrollbar-thumb:hover{background-color:var(--sb-h)}::-webkit-scrollbar-thumb:active{background-color:var(--brand)}}
@media not all and (hover:hover) and (pointer:fine){*{scrollbar-color:var(--sb) transparent}}
@supports not selector(::-webkit-scrollbar){*{scrollbar-width:thin;scrollbar-color:var(--sb) transparent}}
`
