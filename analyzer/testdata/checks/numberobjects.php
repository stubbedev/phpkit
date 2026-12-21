<?php

namespace Checks\NumberObjects;

/**
 * @param numeric-string $numeric
 * @param \GMP|int $gmpOrInt
 * @param \BcMath\Number|int $numberOrInt
 */
function operands(\GMP $gmp, \BcMath\Number $number, \SimpleXMLElement $xml, string $s, int $i, float $f, $numeric, $gmpOrInt, $numberOrInt): void
{
    echo $gmp * 2;
    echo 2 + $gmp;
    echo $gmp ** $i;
    echo $gmp & $numeric;
    echo $gmp << $gmp;
    echo $number * 2;
    echo $number ** $numeric;
    echo $xml * 2;
    echo $xml + $xml;
    echo $gmpOrInt * 2;
    echo -$gmp;
    echo ~$gmp;
    echo -$number;
    echo -$xml;
    echo $gmp ** $s;
    echo $gmp * $f;
    echo $number * $f;
    echo $number & 1;
    echo $xml ** 2;
    echo $xml * $s;
    echo $gmpOrInt ** 2;
    echo $numberOrInt * 2;
    echo ~$number;
}
