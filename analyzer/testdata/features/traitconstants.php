<?php

namespace Features\Constants;

use function PHPStan\dumpType;

trait HasLimit
{
    public const LIMIT = 10;
    final protected const KEPT = 1.5;

    public function limit(): int
    {
        return self::LIMIT;
    }
}

class UsesTrait
{
    use HasLimit;
}

class Conflicts
{
    use HasLimit;
    public const LIMIT = 20;
}

function traits(): void
{
    dumpType(UsesTrait::LIMIT);
    echo HasLimit::LIMIT;
    echo UsesTrait::KEPT;
}
