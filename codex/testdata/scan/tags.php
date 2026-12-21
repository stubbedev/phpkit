<?php

namespace App\Tags;

/**
 * @template T of object super Child = Child
 * @method static list<U> wrap<U of T>(U $item)
 * @phpstan-allow-private-mutation
 */
class Box
{
    /** @phpstan-readonly-allow-private-mutation */
    public int $count = 0;

    /** @var ?int */
    public $value;

    /**
     * @param callable(): void $now
     * @param callable(): void $later
     * @param-immediately-invoked-callable $now
     * @param-later-invoked-callable $later
     */
    public function run(callable $now, callable $later): void {}

    /**
     * @phpstan-assert-if-true !null $this->value
     * @phpstan-assert-if-true int $this->current()
     * @phpstan-assert int $box->count
     */
    public function has(self $box): bool { return true; }

    /** @psalm-mutation-free */
    public function current(): ?int { return $this->value; }

    /** @phpstan-mutation-free */
    public function peek(): ?int { return $this->value; }
}

class Child {}

/**
 * @pure-unless-callable-is-impure $callback
 * @phpstan-pure-unless-parameter-passed $matches
 */
function apply(callable $callback, ?array &$matches = null): mixed { return $callback(); }
