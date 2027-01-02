<?php

declare(strict_types=1);

namespace App;

/**
 * @implements \ArrayAccess<string, mixed>
 */
class Magic implements \ArrayAccess
{
    /** @var list<string> */
    public array $log = [];

    public function __isset(string $name): bool
    {
        $this->log[] = "isset $name";

        return true;
    }

    public function __get(string $name): mixed
    {
        $this->log[] = "get $name";

        return null;
    }

    public function __set(string $name, mixed $value): void
    {
        $this->log[] = "set $name";
    }

    public function offsetExists(mixed $offset): bool
    {
        $this->log[] = "exists $offset";

        return true;
    }

    public function offsetGet(mixed $offset): mixed
    {
        $this->log[] = "item $offset";

        return null;
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
        $this->log[] = "put $offset";
    }

    public function offsetUnset(mixed $offset): void
    {
        $this->log[] = "drop $offset";
    }
}
