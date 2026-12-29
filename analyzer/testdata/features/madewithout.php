<?php

namespace Features\MadeWithout;

use function PHPStan\dumpType;

class Box
{
}

/** @param Box<int> $given */
function madeOrGiven(Box $given, bool $made): void
{
    dumpType($made ? new Box() : $given);
    dumpType($made ? $given : new Box());
}
