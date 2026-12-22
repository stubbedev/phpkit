<?php

declare(strict_types=1);

namespace Checks\HookAliases;

final class Cell
{
    public ?int $value = 0;

    public function clear(): void
    {
        $this->value = null;
    }
}

function takesInt(int $value): void
{
}

final class Holder
{
    public Cell $written {
        set(Cell $value) {
            $this->written = $value;
        }
    }

    public Cell $read {
        get => $this->read;
    }

    public function __construct(Cell $cell)
    {
        $this->written = $cell;
        $this->read = $cell;
    }

    public function throughSetHook(): void
    {
        $alias = $this->written;
        if ($alias->value === null) {
            return;
        }
        $this->written->clear();
        takesInt($alias->value);
    }

    public function throughGetHook(): void
    {
        $alias = $this->read;
        if ($alias->value === null) {
            return;
        }
        $this->read->clear();
        takesInt($alias->value);
    }
}
