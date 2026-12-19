<script lang="ts">
 import createDOMPurify from 'dompurify';
 import {readArtifactText} from '../../../shared/api/artifacts';
 let {id,revision,title}:{id:string;revision:string;title:string}=$props();
 let document=$state(''),error=$state('');
 const purifier=createDOMPurify(window);
 // Preserve embedded raster images only. All other resource URLs remain blocked.
 purifier.addHook('uponSanitizeAttribute',(node,attribute)=>{
  if(attribute.attrName==='src' && !(node.nodeName.toLowerCase()==='img' && /^data:image\/(?:png|jpeg|gif|webp);base64,/i.test(attribute.attrValue))) {
   attribute.keepAttr=false;
  }
 });

 $effect(()=>{
  const controller=new AbortController();
  document='';error='';
  void readArtifactText(id,revision,controller.signal).then(raw=>{
   if(controller.signal.aborted)return;
   const filtered=purifier.sanitize(raw,{
    WHOLE_DOCUMENT:true,RETURN_DOM:true,
    USE_PROFILES:{html:true,svg:true,svgFilters:true},
    FORBID_TAGS:['script','iframe','object','embed','form','link','meta','base','audio','video','foreignObject'],
    FORBID_ATTR:['href','xlink:href','srcset','action','formaction','target','ping'],
   });
   const policy=filtered.ownerDocument.createElement('meta');
   policy.httpEquiv='Content-Security-Policy';
   policy.content="default-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'";
   // Place the policy before the sanitized head's styles and resources.
   const head=filtered.querySelector('head');
   if(!head)throw new Error('Preview document unavailable.');
   head.prepend(policy);
   document='<!doctype html>'+filtered.outerHTML;
  }).catch(cause=>{if(!controller.signal.aborted)error=cause instanceof Error?cause.message:'Preview unavailable.'});
  return()=>controller.abort();
 });
</script>
{#if error}<p role="alert">{error} Download the original to view it.</p>{:else if document}<iframe {title} sandbox="" srcdoc={document}></iframe>{:else}<p role="status">Preparing preview…</p>{/if}
<style>
 iframe{width:100%;height:100%;min-height:320px;border:0;background:var(--ds-color-surface);}
 p{color:var(--ds-color-muted);}
</style>
