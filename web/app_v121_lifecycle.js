/* One persistent server connection for all three modules; no foreground JS timer. */
(()=>{
  if(location.protocol!=='http:'||!['127.0.0.1','localhost'].includes(location.hostname))return;
  let connection;
  function connect(){if(!connection||connection.readyState===EventSource.CLOSED)connection=new EventSource('/events');}
  connect();
  // BFCache/restored pages may have lost their old connection. Reloads and transient
  // disconnects are covered by the server's grace period and EventSource retry.
  addEventListener('pageshow',connect);
  addEventListener('online',connect);
  // Do not close on visibilitychange, blur or opening a file dialog.
})();
