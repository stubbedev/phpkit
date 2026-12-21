<?php

namespace Checks\NumericObjects;

function printed(\GMP $number, \BcMath\Number $decimal): string
{
    echo $number;
    echo $decimal;
    return "{$number}" . (string) $number;
}
