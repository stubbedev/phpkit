<?php

declare(strict_types=1);

namespace App;

final class Point
{
    public string $kind = 'point';

    /** From the left. */
    private readonly int $x;

    private readonly int $y;

    protected ?string $name;

    public function __construct(int $x, int $y, ?string $name = null)
    {
        $this->x = $x;
        $this->y = $y;
        $this->name = $name;
        $this->kind .= $x;
    }

    public function moved(int $by): self
    {
        return new self($this->x + $by, $this->y, $this->name);
    }

    public function same(Point $other): bool
    {
        return $this->x === $other->x && $this->y === $other->y;
    }
}
