<?php

namespace Inspect\Overrides;

abstract class Base
{
    public function reset(): void
    {
    }
}

final class Before extends Base
{
    private int|string $value = 0;

    public function reset(): void
    {
        $this->value = 'reset';
    }

    private function fill(): void
    {
        $this->value = 1;
    }

    public function use(): void
    {
        $this->fill();
        $seen = $this->value;
    }
}

final class After extends Base
{
    private int|string $value = 0;

    private function fill(): void
    {
        $this->value = 1;
    }

    public function use(): void
    {
        $this->fill();
        $seen = $this->value;
    }

    public function reset(): void
    {
        $this->value = 'reset';
    }
}

final class NotOverride extends Base
{
    private int|string $value = 0;

    public function other(): void
    {
        $this->value = 'other';
    }

    private function fill(): void
    {
        $this->value = 1;
    }

    public function use(): void
    {
        $this->fill();
        $seen = $this->value;
    }
}

final class NonPlain extends Base
{
    /** @var int|list<int> */
    private int|array $value = 0;

    public function reset(): void
    {
        $this->value = [];
        $this->value[] = 2;
    }

    private function fill(): void
    {
        $this->value = 1;
    }

    public function use(): void
    {
        $this->fill();
        $seen = $this->value;
    }
}
