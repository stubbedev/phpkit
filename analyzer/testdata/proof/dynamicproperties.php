<?php

declare(strict_types=1);

namespace App\DynamicProperties;

final class Bag
{
    public ?string $a = 'a';
    public ?string $b = 'b';
    /** @var array<int, ?string> */
    public array $items = [];

    /** @param 'a'|'b' $p */
    public function named(string $p): int
    {
        if ($this->$p === null) {
            return 0;
        }
        $this->a = null;
        return strlen($this->$p);
    }

    /** @param 'b' $p */
    public function apart(string $p): int
    {
        if ($this->$p === null) {
            return 0;
        }
        $this->a = null;
        return strlen($this->$p);
    }

    /** @param 'a'|'b' $p */
    public function dynamic(string $p): int
    {
        if ($this->a === null) {
            return 0;
        }
        $this->$p = null;
        return strlen($this->a);
    }

    /**
     * @param 'a'|'b' $p
     * @param 'b' $q
     */
    public function both(string $p, string $q): int
    {
        if ($this->$p === null) {
            return 0;
        }
        $this->$q = null;
        return strlen($this->$p);
    }

    /** @param 'a'|'b' $p */
    public function itself(string $p): int
    {
        $this->$p = 'text';
        return strlen($this->$p);
    }

    /** @param 'a'|'items' $p */
    public function offset(string $p, int $k): int
    {
        if (!isset($this->items[$k])) {
            return 0;
        }
        $this->$p[$k] = null;
        return strlen($this->items[$k]);
    }

    /** @param 'items' $p */
    public function removed(string $p, int $k): int
    {
        if (!isset($this->$p[$k])) {
            return 0;
        }
        unset($this->items[$k]);
        return strlen($this->$p[$k]);
    }

    /** @param 'a'|'b' $p */
    public function aliased(self $other, string $p): int
    {
        if ($other->$p === null) {
            return 0;
        }
        $this->a = null;
        return strlen($other->$p);
    }
}
