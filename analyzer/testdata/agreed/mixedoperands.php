<?php

namespace App\MixedOperands;

/** @param mixed $documented */
function operands($documented, mixed $native, $none, string $name): void
{
    echo $documented & 5;
    echo $native + 5;
    echo $none & 5;
    echo $none & $native;
    echo $native - $none;
    echo $none * constant($name);
    echo constant($name) & $documented;
    echo $none + [];
    echo $native + [];
}
