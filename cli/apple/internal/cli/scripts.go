// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

// JXA sources. Each defines run(argv) and returns a JSON string; user text
// arrives only through argv (see package osa). The *Probe scripts touch the
// app minimally — they only exist to make macOS show (or enforce) its
// permission prompt.

const jxaEsc = `function esc(s){return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/\n/g,'<br>');}`

const (
	mailProbe     = `function run(argv){var M=Application('Mail');return JSON.stringify({accounts:M.accounts().length});}`
	notesProbe    = `function run(argv){var N=Application('Notes');return JSON.stringify({folders:N.folders().length});}`
	calendarProbe = `function run(argv){var C=Application('Calendar');return JSON.stringify({calendars:C.calendars().length});}`
)

// argv: —
const mailMailboxesJS = `function run(argv){
var M=Application('Mail'),out=[];
M.accounts().forEach(function(a){
  a.mailboxes().forEach(function(b){out.push({account:a.name(),mailbox:b.name(),unread:b.unreadCount()});});
});
return JSON.stringify(out);}`

// argv: account ("" = unified inbox), mailbox, limit, unreadOnly ("1"|"0")
const mailListJS = `function run(argv){
var acc=argv[0],box=argv[1],limit=parseInt(argv[2],10),unreadOnly=argv[3]==='1';
var M=Application('Mail');
var mb=acc===''?M.inbox:M.accounts.byName(acc).mailboxes.byName(box);
var msgs=mb.messages,total=msgs.length,out=[];
for(var i=0;i<total&&out.length<limit;i++){
  var m=msgs[i],read=m.readStatus();
  if(unreadOnly&&read)continue;
  out.push({id:m.id(),subject:m.subject(),sender:m.sender(),date:m.dateReceived().toISOString(),read:read});
}
return JSON.stringify(out);}`

// argv: account ("" = unified inbox), mailbox, id
const mailGetJS = `function run(argv){
var acc=argv[0],box=argv[1],id=parseInt(argv[2],10);
var M=Application('Mail');
var mb=acc===''?M.inbox:M.accounts.byName(acc).mailboxes.byName(box);
var m=mb.messages.byId(id);
return JSON.stringify({id:m.id(),subject:m.subject(),sender:m.sender(),
  to:m.toRecipients().map(function(r){return r.address();}),
  cc:m.ccRecipients().map(function(r){return r.address();}),
  date:m.dateReceived().toISOString(),read:m.readStatus(),content:m.content()});}`

// argv: toJSON, ccJSON, subject, body
const mailSendJS = `function run(argv){
var to=JSON.parse(argv[0]),cc=JSON.parse(argv[1]),subject=argv[2],body=argv[3];
var M=Application('Mail');
var msg=M.OutgoingMessage({subject:subject,content:body,visible:false});
M.outgoingMessages.push(msg);
to.forEach(function(a){msg.toRecipients.push(M.ToRecipient({address:a}));});
cc.forEach(function(a){msg.ccRecipients.push(M.CcRecipient({address:a}));});
msg.send();
return JSON.stringify({sent:true,to:to,cc:cc,subject:subject});}`

const notesFoldersJS = `function run(argv){
var N=Application('Notes'),out=[];
N.folders().forEach(function(f){out.push({id:f.id(),folder:f.name(),notes:f.notes().length});});
return JSON.stringify(out);}`

// argv: folder ("" = every folder), limit
const notesListJS = `function run(argv){
var folder=argv[0],limit=parseInt(argv[1],10);
var N=Application('Notes'),out=[];
var folders=folder===''?N.folders():[N.folders.byName(folder)];
folders.forEach(function(f){
  var ns=f.notes,total=ns.length;
  for(var i=0;i<total&&out.length<limit;i++){
    var n=ns[i];
    out.push({id:n.id(),name:n.name(),folder:f.name(),modified:n.modificationDate().toISOString()});
  }
});
return JSON.stringify(out);}`

// argv: id
const notesGetJS = `function run(argv){
var N=Application('Notes');
var n=N.notes.byId(argv[0]);
return JSON.stringify({id:n.id(),name:n.name(),created:n.creationDate().toISOString(),
  modified:n.modificationDate().toISOString(),text:n.plaintext(),html:n.body()});}`

// argv: folder ("" = first folder), title, body
const notesCreateJS = jxaEsc + `
function run(argv){
var folder=argv[0],title=argv[1],body=argv[2];
var N=Application('Notes');
var f=folder===''?N.folders[0]:N.folders.byName(folder);
var n=N.Note({name:title,body:'<div><h1>'+esc(title)+'</h1></div>'+(body===''?'':'<div>'+esc(body)+'</div>')});
f.notes.push(n);
return JSON.stringify({id:n.id(),name:n.name(),folder:f.name()});}`

// argv: id, text
const notesAppendJS = jxaEsc + `
function run(argv){
var N=Application('Notes');
var n=N.notes.byId(argv[0]);
n.body=n.body()+'<div>'+esc(argv[1])+'</div>';
return JSON.stringify({id:n.id(),name:n.name(),appended:true});}`

const calendarListJS = `function run(argv){
var C=Application('Calendar'),out=[];
C.calendars().forEach(function(c){out.push({id:c.id(),calendar:c.name(),writable:c.writable()});});
return JSON.stringify(out);}`

// argv: calendar ("" = every calendar), fromISO, toISO, limit
const eventsListJS = `function run(argv){
var cal=argv[0],from=new Date(argv[1]),to=new Date(argv[2]),limit=parseInt(argv[3],10);
var C=Application('Calendar'),out=[];
var cals=cal===''?C.calendars():[C.calendars.byName(cal)];
cals.forEach(function(c){
  var evs=c.events.whose({_and:[{startDate:{_greaterThan:from}},{startDate:{_lessThan:to}}]})();
  evs.forEach(function(e){
    out.push({id:e.uid(),calendar:c.name(),title:e.summary(),start:e.startDate().toISOString(),
      end:e.endDate().toISOString(),allDay:e.alldayEvent(),location:e.location()||'',notes:e.description()||''});
  });
});
out.sort(function(a,b){return a.start<b.start?-1:a.start>b.start?1:0;});
return JSON.stringify(out.slice(0,limit));}`

// argv: calendar, title, startISO, endISO, location, notes, allDay ("1"|"0")
const eventCreateJS = `function run(argv){
var C=Application('Calendar');
var c=C.calendars.byName(argv[0]);
var props={summary:argv[1],startDate:new Date(argv[2]),endDate:new Date(argv[3]),alldayEvent:argv[6]==='1'};
if(argv[4]!=='')props.location=argv[4];
if(argv[5]!=='')props.description=argv[5];
var e=C.Event(props);
c.events.push(e);
return JSON.stringify({id:e.uid(),calendar:c.name(),title:e.summary(),start:e.startDate().toISOString(),end:e.endDate().toISOString()});}`
