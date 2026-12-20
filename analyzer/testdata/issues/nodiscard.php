<?php

namespace App\NoDiscard;

#[\NoDiscard]
function mustUse(): int
{
    return 1;
}

function mayDrop(): int
{
    return 2;
}

#[\NoDiscard]
function nothing(): void
{
}

final class Lock
{
    #[\NoDiscard]
    public function acquire(): bool
    {
        return true;
    }
}

function calls(Lock $lock): int
{
    mustUse();
    (void) mustUse();
    (void) mayDrop();
    $lock->acquire();
    (void) $lock->acquire();
    return mustUse();
}
