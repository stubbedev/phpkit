<?php

namespace ClosuresForTemplates;

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Items
{
    /** @param (callable(TValue, TKey): bool)|TValue|string $key */
    public function contains(mixed $key): bool { return $key !== null; }

    /** @param TValue $value */
    public function holds(mixed $value): bool { return $value !== null; }

    /** @param (callable(TValue, TKey): bool)|\Closure $callback */
    public function every(callable $callback): bool { return $callback !== 'strlen'; }

    /** @return bool */
    public function checks(\Closure $check, callable $any): bool
    {
        return $this->contains($check) && $this->contains($any) && $this->every($check);
    }

    /**
     * @param \Closure(TValue, TKey): bool $check
     * @param TValue $value
     */
    public function known(\Closure $check, mixed $value): bool
    {
        return $this->contains($check) && $this->contains($value) && $this->contains('name') && $this->holds($value);
    }
}
