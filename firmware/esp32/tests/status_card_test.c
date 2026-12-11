#include "status_card.h"
#include <assert.h>
#include <string.h>
static unsigned rows, ink, commits, aborts;
static bool fail;
static unsigned height = 480, stride = 100, passes = 2;
static int begin(void *ctx) { (void)ctx; rows=ink=0; return 0; }
static int write_row(void *ctx,uint8_t pass,uint32_t at,const uint8_t *p,size_t n) {
    (void)ctx;
    assert(n==stride && pass==rows/height && at==(rows%height)*stride);
    if (stride == 16) assert((p[n-1] & 0x3fu) == 0); // 122-pixel rows have six pad bits.
    for (size_t i=0;i<n;i++) ink+=p[i]!=0;
    rows++; return fail ? -1 : 0;
}
static int commit(void *ctx) { (void)ctx; commits++; assert(rows==height*passes && ink>0); return 0; }
static int abort_card(void *ctx) { (void)ctx; aborts++; return 0; }
int main(void) {
    ep_sink sink={NULL,begin,write_row,commit,abort_card};
    ep_screen s={.config={.width=800,.height=480,.passes=2,.minimum_full_ms=180000},.current_image=true};
    unsigned last=0; uint8_t d[4]={6,0,0,1};
    assert(!ep_status_render(&s,sink,&last,179999,d)); s.state=1;
    assert(!ep_status_render(&s,sink,&last,180000,d)); s.state=3;
    assert(ep_status_render(&s,sink,&last,180000,d) && commits==1 && !s.current_image);
    assert(!ep_status_render(&s,sink,&last,360000,d));
    d[0]=7;d[1]=3;d[2]=1;
    assert(ep_status_render(&s,sink,&last,360000,d) && commits==2);
    d[0]=1; assert(!ep_status_render(&s,sink,&last,540000,d));
    fail=true;d[0]=6;assert(ep_status_render(&s,sink,&last,540000,d) && s.fatal && aborts==1);
    assert(!ep_status_render(&s,sink,&last,720000,d));
    height=250; stride=16; passes=1; fail=false; last=0; d[0]=0; d[1]=0;
    s.fatal=false; s.config.width=122; s.config.height=250; s.config.passes=1;
    assert(ep_status_render(&s,sink,&last,720000,d) && commits==3 && !s.fatal);
    return 0;
}
