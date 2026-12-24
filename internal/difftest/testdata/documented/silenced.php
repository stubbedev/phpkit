<?php

namespace Sample;

final class Silenced
{
    public function told(): void
    {
        // @phpstan-ignore-next-line
        echo $absent;
    }

    public function left(array $values): int
    {
        // @phpstan-ignore-next-line
        return count($values) >= 0 ? 1 : 2;
    }
}
