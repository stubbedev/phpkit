<?php

namespace ClosureCalls;

final class Holder
{
    private ?string $value = null;

    private function noop(): void
    {
    }

    public function direct(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->noop();
        return strlen($this->value);
    }

    public function closure(): \Closure
    {
        return function (): int {
            if ($this->value === null) {
                return 0;
            }
            $this->noop();
            return strlen($this->value);
        };
    }

    public function set(string $value): void
    {
        $this->value = $value;
    }
}
