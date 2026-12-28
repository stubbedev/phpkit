<?php

namespace Shape;

/**
 * @template T
 * @phpstan-type Size array{wide: int, high: int}
 */
abstract class Figure implements Drawn
{
    const SIDES = 0;
    const LABEL = 'figure';

    /** @var T */
    protected $held;

    public $name = 'figure';

    /** @param T $held */
    public function __construct($held)
    {
        $this->held = $held;
    }

    /** @return T */
    public function held()
    {
        return $this->held;
    }

    /** @return Size */
    public function size(): array
    {
        return ['wide' => 1, 'high' => static::SIDES];
    }

    abstract public function area(): int;

    public function draw(string $with, int $times = 1): string
    {
        return $with . $times;
    }

    protected function hidden(): int
    {
        return 1;
    }
}
