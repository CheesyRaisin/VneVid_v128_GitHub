/* v128 release identification, existing About dialog otherwise unchanged. */
{const b=$('aboutBtn'),fn=b.onclick;b.onclick=e=>{fn?.(e);const d=document.querySelector('dialog.v108About[open] .v69DialogHead strong');if(d)d.textContent=d.textContent.replace('v119','v128')};}
