<?php

namespace AnonymousBodies;

final class Outer
{
    private ?string $value = null;

    private function make(): object
    {
        return new class {
            public ?string $value = null;

            public function clear(): void
            {
                $this->value = null;
            }
        };
    }

    public function run(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $made = $this->make();
        return strlen($this->value) + count([$made]);
    }

    private function makeVoid(): void
    {
        error_log((new class {
            public ?string $value = null;

            public function clear(): void
            {
                $this->value = null;
            }
        })::class);
    }

    public function runVoid(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->makeVoid();
        return strlen($this->value);
    }
}
