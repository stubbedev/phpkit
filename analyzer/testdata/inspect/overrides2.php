<?php

namespace Inspect\Overrides2;

abstract class Base
{
    public function reset(): static
    {
        return $this;
    }

    public function clear(): void
    {
    }
}

final class Fluent extends Base
{
    private int|string $value = 0;

    public function reset(): static
    {
        $this->value = 'reset';
        return $this;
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

final class Helper extends Base
{
    private int|string|null $value = 0;

    private function assignNull(): void
    {
        $this->value = null;
    }

    public function clear(): void
    {
        $this->assignNull();
        strlen('x');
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

final class Closures extends Base
{
    private int|string|null $value = 0;

    public function clear(): void
    {
        $this->value = 'c';
        strlen('x');
    }

    private function fill(): void
    {
        $this->value = 1;
        $f = function (): void {
            $this->value = 'closure';
        };
    }

    public function use(): void
    {
        $this->fill();
        $seen = $this->value;
    }
}

final class Other extends Base
{
    private int|string|null $value = 0;

    public function clear(): void
    {
        $o = new self();
        $o->value = 'other';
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

class NotFinal extends Base
{
    private int|string|null $value = 0;

    public function clear(): void
    {
        $this->value = 'c';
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
