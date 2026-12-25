<?php

namespace Bits;

final class Combined
{
    public function __construct(private ?int $mode)
    {
    }

    public function requires(): bool
    {
        return 1 === (1 & $this->mode);
    }

    public function gathered(int $limit, int $other): int
    {
        $short = 0;
        $short |= $limit < 10;
        $short |= $other;

        return $short;
    }

    public function texts(string $left, string $right): string
    {
        return $left & $right;
    }

    public function numbers(int $left, int $right): int
    {
        return $left ^ $right << 2;
    }
}
