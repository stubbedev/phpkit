<?php

namespace Loose\NullablePurity;

final class Reader
{
    /** @phpstan-pure */
    public function read(): int
    {
        return 1;
    }
}

function discard(?Reader $reader): void
{
    $reader->read();
}
