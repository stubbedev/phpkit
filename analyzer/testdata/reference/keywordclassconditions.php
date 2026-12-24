<?php

namespace KeywordClassConditions;

final class Scalar
{
}

final class Other
{
}

/** @return ($value is Scalar ? int : string) */
function kind(object $value): int|string
{
    return $value instanceof Scalar ? 1 : '';
}

function classes(Other $other, Scalar $scalar, object $any): void
{
    \PHPStan\dumpType(kind($other));
    \PHPStan\dumpType(kind($scalar));
    \PHPStan\dumpType(kind($any));
}
