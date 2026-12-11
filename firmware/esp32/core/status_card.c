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
static void line(uint8_t *row, unsigned count, unsigned col, unsigned width, const char *text, unsigned y) {
    unsigned chars = (unsigned)strlen(text);
    unsigned scale = width / (chars * 6u + 4u);
    if (scale > 4) scale = 4;
    if (scale == 0) scale = 1;
    if (y >= 7u * scale) return;
    unsigned span = chars * 6u * scale;
    unsigned left = width > span ? (width - span) / 2u : 0;
    for (unsigned i=0; i<chars; i++) {
        char c=text[i];
        if (c<'A' || c>'Z') continue;
        for (unsigned x=0;x<5u*scale;x++) {
            unsigned bit=left+i*6u*scale+x;
            if (bit >= width || bit/8u < col || bit/8u >= col + count) continue;
            if (font[c-'A'][x/scale] & (1U<<(y/scale))) row[bit/8u-col] |= (uint8_t)(128U>>(bit%8u));
        }
    }
}
static bool draw(ep_sink *s, ep_screen_config config, uint8_t phase, uint8_t failure) {
    uint8_t row[128];
    unsigned stride = ((unsigned)config.width + 7u) / 8u;
    if (s->begin(s->context)) return false;
    for (uint8_t pass=0;pass<config.passes;pass++) {
        for (unsigned y=0;y<config.height;y++) {
            for (unsigned col=0;col<stride;) {
                unsigned count = stride-col;
                if (count > sizeof row) count = sizeof row;
                memset(row,0,count);
                line(row,count,col,config.width,"DISPLAY STATUS",y-config.height/6u);
                line(row,count,col,config.width,labels[phase],y-3u*config.height/8u);
                if (failure) {
                    line(row,count,col,config.width,"LAST FAILURE",y-4u*config.height/7u);
                    line(row,count,col,config.width,labels[failure],y-2u*config.height/3u);
                }
                if (s->write(s->context,pass,y*stride+col,row,count)) return false;
                col += count;
            }
        }
    }
    return s->commit(s->context)==0;
}
// This runs on the panel owner only, when both input queues are idle.
bool ep_status_render(ep_screen *s, ep_sink sink, unsigned *last, uint64_t now, const uint8_t d[4]) {
    if (s->fatal || s->state==1 || s->state==2 ||
        !s->config.width || !s->config.height || !s->config.passes ||
        now<s->last_refresh || now-s->last_refresh<s->config.minimum_full_ms) return false;

    // Keep the last failed stage visible across the next short retry.
    uint8_t phase=d[2] && d[0]!=6 && d[0]!=11 ? 7 : d[0];
    if (phase>=sizeof labels/sizeof labels[0] || d[1]>=sizeof labels/sizeof labels[0]) return false;
    unsigned code=1U+phase+16U*d[1];
    if (*last==code) return false;
    *last=code;
    s->current_image=false;
    if (!draw(&sink,s->config,phase,d[1])) { (void)sink.abort(sink.context); s->fatal=true; }
    return true;
}
