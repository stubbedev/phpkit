<?php
namespace Checks\Cloning;
enum E { case A; }
interface I {}
class Copies
{
    /**
     * @template T of I
     * @param callable(int): int $callable
     * @param object{a: int} $shape
     * @param T $item
     * @param I&\Countable $both
     * @param iterable<int> $values
     */
    public function all(\Closure $closure, callable $callable, object $shape, $item, $both, iterable $values, ?I $maybe, int|I $mixed): void
    {
        $held = function (): void {
        };
        echo gettype(clone $held);
        echo gettype(clone $closure);
        echo gettype(clone $callable);
        echo gettype(clone $shape);
        echo gettype(clone $item);
        echo gettype(clone $both);
        echo gettype(clone $values);
        echo gettype(clone $maybe);
        echo gettype(clone $mixed);
        echo gettype(clone E::A);
    }
}
