#include "status_card.h"
#include <assert.h>
#include <string.h>
static unsigned rows, ink, commits, aborts;
static bool fail;
static int begin(void *ctx) { (void)ctx; rows=ink=0; return 0; }
static int write_row(void *ctx,uint8_t pass,uint32_t at,const uint8_t *p,size_t n) {
    (void)ctx;
    assert(n==100 && pass==rows/480 && at==(rows%480)*100);
    for (size_t i=0;i<n;i++) ink+=p[i]!=0;
    rows++; return fail ? -1 : 0;
}
static int commit(void *ctx) { (void)ctx; commits++; assert(rows==960 && ink>0); return 0; }
static int abort_card(void *ctx) { (void)ctx; aborts++; return 0; }
int main(void) {
    ep_screen s={.sink={NULL,begin,write_row,commit,abort_card},.config={.minimum_full_ms=180000},.current_image=true};
    unsigned last=0; uint8_t d[4]={6,0,0,1};
    assert(!ep_status_render(&s,&last,179999,d)); s.state=1;
    assert(!ep_status_render(&s,&last,180000,d)); s.state=3;
    assert(ep_status_render(&s,&last,180000,d) && commits==1 && !s.current_image);
    assert(!ep_status_render(&s,&last,360000,d));
    d[0]=7;d[1]=3;d[2]=1;
    assert(ep_status_render(&s,&last,360000,d) && commits==2);
    d[0]=1; assert(!ep_status_render(&s,&last,540000,d));
    fail=true;d[0]=6;assert(ep_status_render(&s,&last,540000,d) && s.fatal && aborts==1);
    assert(!ep_status_render(&s,&last,720000,d));
    return 0;
}
