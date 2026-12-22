<?php

namespace Features\ConstantCasts;

use function PHPStan\dumpType;

class Casts
{
    const A = (int) '5';

    public function t(): void
    {
        dumpType(self::A);
    }
}
