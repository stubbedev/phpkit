<?php

namespace ReferencedProperties;

class Stacks
{
    /** @var array<int>|null */
    private $moved = [1];
    /** @var array<int>|null */
    private $filled = [1];
    /** @var array<int>|null */
    private $emptied = [1];
    /** @var array<int>|null */
    private $untyped = [1];
    /** @var array<int>|null */
    private $named = [1];
    /** @var array<int>|null */
    private static $shared = [1];
    /** @var array<mixed>|null */
    private $items;
    /** @var array<int>|int|null */
    private $told = 1;

    public function run(): void
    {
        next($this->moved);
        $this->fill($this->filled);
        $this->clear($this->emptied);
        $this->loose($this->untyped);
        $this->second(b: $this->named, a: 1);
        $this->clear(self::$shared);
        preg_match('/a/', 'a', $this->items['found']);
        $this->tell($this->told);
        var_dump($this->moved, $this->filled, $this->emptied, $this->untyped);
        var_dump($this->named, self::$shared, $this->items, $this->told);
    }

    /** @param array<int> $a */
    private function fill(array &$a): void
    {
        $a[] = 1;
    }

    /** @param array<int>|null $a */
    private function clear(?array &$a): void
    {
        $a = $a === null ? [] : null;
    }

    /** @param mixed $a */
    private function loose(&$a): void
    {
        $a = null;
    }

    /** @param array<int>|null $b */
    private function second(int $a, ?array &$b): void
    {
        $b = $a > 1 ? [] : null;
    }

    /** @param-out array<int> $a */
    private function tell(mixed &$a): void
    {
        $a = [1];
    }
}
