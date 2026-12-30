<?php

namespace A;

use B\C;
use B\D;

// one
# two

/* three
   four */

/**
 * Doc.
 */
#[C(
    1,
)]
class X
{
    // region Parts of it
    public array $a = [
        1,
    ];
    #region
    public int $b = 1;
    #endregion
    //endregion

    // regions are no region
    // of their own

    public function b(): string
    {
        foo(
            (int) $a,
            "{$this->a[
                0
            ]}",
        );
        if ($a):
            echo 1;
        elseif ($b):
            echo 2;
        endif;

        return <<<EOT
            text {$this->a[0]} {
            EOT;
    }
}

use B\E;
use B\F;
