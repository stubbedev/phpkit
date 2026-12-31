<?php

declare(strict_types=1);

namespace Quiet;

final class Price
{
    public function __construct(private int $amount) {}

    public function doubled(): int
    {
        return $this->times(2);
    }

    private function times(int $by): int
    {
        /* times */
        return $this->amount * $by;
    }
}
