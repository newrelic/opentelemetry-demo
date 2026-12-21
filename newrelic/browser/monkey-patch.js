const env = process.env;
const nrsnippet = `
<script type="text/javascript">!function(){if(navigator.sendBeacon){const n=navigator.sendBeacon,a="/v1/traces";navigator.sendBeacon=function(t,e){return!(!t||"string"!=typeof t||!t.includes(a))||n.apply(this,arguments)}}}();</script>
<script type="text/javascript">window.NREUM||(NREUM={});NREUM.init={harvest:{interval:5},session_replay:{enabled:true,block_selector:'',mask_text_selector:'*',sampling_rate:10.0,error_sampling_rate:100.0,mask_all_inputs:true,collect_fonts:true,inline_images:false,inline_stylesheet:true,fix_stylesheets:true,preload:false,mask_input_options:{}},distributed_tracing:{enabled:true,exclude_newrelic_header:true,cors_use_newrelic_header:false,cors_use_tracecontext_headers:true},performance:{capture_measures:true},browser_consent_mode:{enabled:false},privacy:{cookies_enabled:true},ajax:{deny_list:["bam.nr-data.net","*/otlp-http/v1/traces","*/v1/traces"]}};NREUM.loader_config={accountID:"${env.NEW_RELIC_BROWSER_ACCOUNT_ID}",trustKey:"${env.NEW_RELIC_BROWSER_TRUST_KEY}",agentID:"${env.NEW_RELIC_BROWSER_AGENT_ID}",licenseKey:"${env.NEW_RELIC_BROWSER_LICENSE_KEY}",applicationID:"${env.NEW_RELIC_BROWSER_APPLICATION_ID}"};NREUM.info={beacon:"bam.nr-data.net",errorBeacon:"bam.nr-data.net",licenseKey:"${env.NEW_RELIC_BROWSER_LICENSE_KEY}",applicationID:"${env.NEW_RELIC_BROWSER_APPLICATION_ID}",sa:1};</script>
<script src="https://js-agent.nr-assets.net/nr-loader-spa-1.320.0.min.js"></script>
<script type="text/javascript">!function(){const t=t=>t.startsWith("/cart/checkout/")&&t.length>15?"/cart/checkout/[orderId]":t.startsWith("/product/")&&t.length>9?"/product/[productId]":void 0,e=()=>{setTimeout((()=>{if(window.newrelic&&"function"==typeof window.newrelic.interaction){const e=t(window.location.pathname);newrelic.interaction().setName(e).save(),newrelic.setCurrentRouteName(e)}}),150)},n=history.pushState;history.pushState=function(){n.apply(this,arguments),e()};const i=history.replaceState;history.replaceState=function(){i.apply(this,arguments),e()},window.addEventListener("popstate",e),window.addEventListener("load",(()=>{if(window.newrelic){const e=t(window.location.pathname);newrelic.setPageViewName(e)}}))}();</script>
<script type="text/javascript">
  // Ties New Relic's "Unique users" to the same per-browser userId
  // SessionIdProcessor already stamps on every span as enduser.id (see
  // src/frontend/gateways/Session.gateway.ts) - without this, NR has no
  // identity to count and "Unique users" stays 0 even though sessions
  // report fine.
  window.addEventListener('load', () => {
    if (!window.newrelic) return;
    try {
      const session = JSON.parse(localStorage.getItem('session'));
      if (session && session.userId) {
        newrelic.setUserId(session.userId);
      }
    } catch (e) {}
  });
</script>`;

const http = require("http");
const origCreate = http.createServer;
// http.createServer([options][, requestListener]) takes the listener last and
// the options first, and Next.js 16 passes both, so the listener is the last
// argument when it is a function.
// https://nodejs.org/api/http.html#httpcreateserveroptions-requestlistener
http.createServer = (...args) => {
  const handler = typeof args[args.length - 1] === "function" ? args.pop() : undefined;
  return origCreate.call(http, ...args, (req, res) => {
    delete req.headers["accept-encoding"];
    const origHead = res.writeHead;
    res.writeHead = (...args) => {
      res.removeHeader("content-length");
      res.removeHeader("etag");
      return origHead.apply(res, args);
    };
    const origWrite = res.write;
    res.write = (chunk, ...args) => {
      const cType = res.getHeader("content-type");
      if (env.NEW_RELIC_BROWSER_LICENSE_KEY && cType && cType.includes("text/html") && chunk) {
        const s = chunk.toString();
        if (s.includes("<head>")) {
          chunk = Buffer.from(s.replace("<head>", "<head>" + nrsnippet));
          res.write = origWrite;
        }
      }
      return origWrite.call(res, chunk, ...args);
    };
    const origEnd = res.end;
    res.end = (chunk, ...args) => {
      if (chunk) res.write(chunk);
      return origEnd.call(res, undefined, ...args);
    };
    if (handler) handler(req, res);
  });
};