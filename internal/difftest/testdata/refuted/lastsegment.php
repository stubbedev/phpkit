<?php

$unset = [];
$items = new class($unset) implements ArrayAccess {
    public function __construct(private array &$unset)
    {
    }

    public function offsetExists(mixed $offset): bool
    {
        return $offset !== null && !str_contains((string) $offset, '.') && $offset !== 'last';
    }

    public function offsetGet(mixed $offset): mixed
    {
        return $this;
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
    }

    public function offsetUnset(mixed $offset): void
    {
        $this->unset[] = $offset;
    }
};
foreach (['last', 'a.last', 'a.b.c.last', 'a..last', '.last'] as $key) {
    Illuminate\Support\Arr::forget($items, $key);
}

return $unset === array_fill(0, 5, 'last') && explode('.', '') === [''];
