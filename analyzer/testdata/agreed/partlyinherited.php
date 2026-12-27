<?php

namespace Agreed\PartlyInherited;

abstract class Source
{
    /** @return positive-int|false */
    abstract public function position(): int|false;

    /** @return list<int>|string */
    abstract public function items(): array|string;

    /** @return array<int>|null */
    abstract public function numbers();

    /** @return non-empty-string|null */
    abstract public function name(): ?string;
}

class Known extends Source
{
    public function position(): int
    {
        return 1;
    }

    public function items(): array
    {
        return ['a'];
    }

    public function numbers(): array
    {
        return ['x'];
    }

    public function name(): string
    {
        return '';
    }
}

function negative(Known $known): bool
{
    return $known->position() < 0;
}
