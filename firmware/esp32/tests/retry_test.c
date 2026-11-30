#include "retry.h"
#include <assert.h>
int main(void) {
    unsigned attempt=0;
    for (unsigned i=0;i<8;i++) {
        unsigned expected=1000U<<(i<6 ? i : 6);
        assert(ep_retry_delay(&attempt,0,500)==expected+500);
    }
    assert(ep_retry_delay(&attempt,59999999,501)==64000);
    assert(ep_retry_delay(&attempt,60000000,0)==1000);
    assert(ep_retry_delay(&attempt,1,0)==2000);
    return 0;
}
