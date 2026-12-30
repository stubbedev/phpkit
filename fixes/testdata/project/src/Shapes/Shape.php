<?php

declare(strict_types=1);

namespace App\Shapes;

use DateTimeInterface;

interface Shape
{
    public function area(int|float $scale = 1): float;

    /** @return list<Shape> */
    public function &parts(?DateTimeInterface $before, Shape ...$others): array;

    public static function named(string $name = PHP_EOL): static;
}
