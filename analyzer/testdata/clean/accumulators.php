<?php

namespace Accumulators;

interface Result
{
    public function failed(): bool;

    public function output(): string;
}

class Step
{
    public function run(): Result
    {
        throw new \LogicException();
    }
}

/**
 * @template TValue
 */
class Steps
{
    /** @param list<TValue> $items */
    public function __construct(private array $items)
    {
    }

    /**
     * @template TInitial
     * @template TCarry
     * @param callable(TInitial|TCarry, TValue): TCarry $callback
     * @param TInitial $initial
     * @return TInitial|TCarry
     */
    public function reduce(callable $callback, $initial = null)
    {
        $carry = $initial;
        foreach ($this->items as $item) {
            $carry = $callback($carry, $item);
        }
        return $carry;
    }
}

/** @param Steps<Step> $steps */
function lastOutput(Steps $steps): void
{
    $steps->reduce(function ($previous, Step $step) {
        if ($previous && $previous->failed()) {
            return $previous;
        }
        $len = fn () => strlen($previous->output());
        return $step->run();
    });
}
