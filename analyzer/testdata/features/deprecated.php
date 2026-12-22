<?php

namespace Features\Deprecated;

use function PHPStan\dumpType;

class Old
{
    #[\Deprecated]
    public const OLD = 1;

    #[\Deprecated('use g', since: '1.0')]
    public function f(): int
    {
        return 1;
    }

}

enum OldCase
{
    #[\Deprecated]
    case A;
    case B;
}

#[\Deprecated('no')]
function old(): void
{
}

function calls(Old $o): void
{
    old();
    $o->f();
    echo Old::OLD;
    dumpType(OldCase::A);
    dumpType($o->f());
}
