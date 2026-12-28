<?php

namespace Unboundselftemplates;

/**
 * @template TKey
 * @template T
 */
final class Coll
{
    /** @param callable(mixed...): iterable<TKey, T> $source */
    private function __construct(private $source)
    {
    }

    public function source(): callable
    {
        return $this->source;
    }

    /** @return self<TKey, T> */
    public function same($source): self
    {
        return new self($source);
    }

    /** @return self<int, string> */
    public static function known(): self
    {
        return new self(static fn(): array => ['a']);
    }
}
