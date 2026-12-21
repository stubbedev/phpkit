<?php

namespace Inspect\ConstantFold;

const BASE = 5;

class Folded
{
    const A = 3;
    const PRODUCT = self::A * 2;
    const QUOTIENT = self::A / 2;
    const WHOLE = 12 / self::A;
    const REMAINDER = self::A % 2;
    const POWER = self::A ** 3;
    const NEGATIVE_POWER = 2 ** -1;
    const SHIFTED = self::A << 4;
    const MASK = self::A | 8;
    const BOTH = self::A & 1;
    const EITHER = self::A ^ 1;
    const CHAINED = self::PRODUCT * self::A - 1;
    const GLOBAL = BASE * 2;
}

function folded(): void
{
    $product = Folded::PRODUCT;
    $quotient = Folded::QUOTIENT;
    $whole = Folded::WHOLE;
    $remainder = Folded::REMAINDER;
    $power = Folded::POWER;
    $negativePower = Folded::NEGATIVE_POWER;
    $shifted = Folded::SHIFTED;
    $mask = Folded::MASK;
    $both = Folded::BOTH;
    $either = Folded::EITHER;
    $chained = Folded::CHAINED;
    $global = Folded::GLOBAL;
}
