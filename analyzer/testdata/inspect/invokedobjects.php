<?php
namespace InvokedObjects;

class Typed { public function __invoke(int $n): string { return (string) $n; } }
class Other { public function __invoke(string $s): int { return (int) $s; } }
class Hidden { private function __invoke(int $n): string { return (string) $n; } }
class Nothing { public function __invoke(): void { } }

/** @template T */
abstract class Producer
{
    /** @return T */
    abstract public function __invoke();
}

class Wraps
{
    /**
     * @template U
     * @param U $u
     * @return list<U>
     */
    public function __invoke($u) { return [$u]; }
}

/**
 * @template B of Typed
 * @param Producer<int> $producer
 * @param B $bounded
 */
function invoked(Typed $typed, Producer $producer, ?Typed $nullable, Typed|\Closure $callable, Typed|Other $either, Hidden $hidden, Typed $bounded): void
{
    $results = [$typed(1), $producer(), (new Wraps)('x'), $nullable(1), $callable(1), $either(1), $hidden(1), $bounded(1)];
    $closure = $typed(...);
    $results = [$typed('a'), $typed(), $typed(1, 2), $typed(m: 1), $bounded('a')];
}

function invokedNothing(Nothing $nothing): void
{
    $result = $nothing();
}
