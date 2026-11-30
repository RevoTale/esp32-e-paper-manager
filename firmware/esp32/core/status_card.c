#include "status_card.h"
#include <string.h>

// Five columns per capital letter, least significant bit is the top row.
static const uint8_t font[26][5] = {
    {126,9,9,9,126},{127,73,73,73,54},{62,65,65,65,34},{127,65,65,34,28},
    {127,73,73,73,65},{127,9,9,9,1},{62,65,73,73,122},{127,8,8,8,127},
    {0,65,127,65,0},{32,64,65,63,1},{127,8,20,34,65},{127,64,64,64,64},
    {127,2,4,2,127},{127,4,8,16,127},{62,65,65,65,62},{127,9,9,9,6},
    {62,65,81,33,94},{127,9,25,41,70},{38,73,73,73,50},{1,1,127,1,1},
    {63,64,64,64,63},{31,32,64,32,31},{63,64,56,64,63},{99,20,8,20,99},
    {7,8,112,8,7},{97,81,73,69,67}
};
static const char *const labels[] = {"WAITING FOR SETUP","JOINING WIFI","CONNECTING TCP","CHECKING TLS",
    "ENROLLING DISPLAY","AUTHENTICATING","MANAGER CONNECTED","RETRYING","RESOLVING DNS","TLS PIN MISMATCH","CERTIFICATE INVALID","RADIO INIT FAILED"};
static void line(uint8_t row[100], const char *text, unsigned y) {
    if (y >= 28) return;
    for (unsigned i=0; text[i] && i<30; i++) {
        char c=text[i];
        if (c<'A' || c>'Z') continue;
        for (unsigned x=0;x<20;x++) {
            unsigned bit=40+i*24+x;
            if (font[c-'A'][x/4] & (1U<<(y/4))) row[bit/8] |= (uint8_t)(128U>>(bit%8));
        }
    }
}
static bool draw(ep_sink *s, uint8_t phase, uint8_t failure) {
    uint8_t row[100];
    if (s->begin(s->context)) return false;
    for (uint8_t pass=0;pass<2;pass++) {
        for (unsigned y=0;y<480;y++) {
            memset(row,0,sizeof row);
            line(row,"DISPLAY STATUS",y-80);
            line(row,labels[phase],y-180);
            if (failure) { line(row,"LAST FAILURE",y-275); line(row,labels[failure],y-320); }
            if (s->write(s->context,pass,y*100,row,sizeof row)) return false;
        }
    }
    return s->commit(s->context)==0;
}
// This runs on the panel owner only, when both input queues are idle.
bool ep_status_render(ep_screen *s, unsigned *last, uint64_t now, const uint8_t d[4]) {
    if (s->fatal || s->state==1 || s->state==2 ||
        now-s->last_refresh<s->config.minimum_full_ms) return false;

    // Keep the last failed stage visible across the next short retry.
    uint8_t phase=d[2] && d[0]!=6 && d[0]!=11 ? 7 : d[0];
    if (phase>=sizeof labels/sizeof labels[0] || d[1]>=sizeof labels/sizeof labels[0]) return false;
    unsigned code=1U+phase+16U*d[1];
    if (*last==code) return false;
    *last=code;
    s->current_image=false;
    if (!draw(&s->sink,phase,d[1])) { (void)s->sink.abort(s->sink.context); s->fatal=true; }
    return true;
}
