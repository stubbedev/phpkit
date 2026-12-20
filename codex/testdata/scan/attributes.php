<?php

namespace Scan\Attributes;

#[\NoDiscard]
function mustUse(): int
{
    return 1;
}

#[\Deprecated]
function old(): void
{
}

final class Locks
{
    #[\NoDiscard('the lock is released when the result is dropped')]
    public function acquire(): bool
    {
        return true;
    }
}
