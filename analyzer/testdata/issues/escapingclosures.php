<?php

namespace EscapingClosures;

final class UnknownClosure
{
    private ?string $value = null;

    public function handOut(string $method): \Closure
    {
        return function () use ($method): void {
            $this->$method();
        };
    }

    private function outside(): void
    {
        error_log('outside');
    }

    public function run(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->outside();
        return strlen($this->value);
    }
}

final class CallingClosure
{
    private ?string $value = null;

    public function handOut(): \Closure
    {
        return function (): void {
            $this->clear();
        };
    }

    private function clear(): void
    {
        $this->value = null;
    }

    private function outside(): void
    {
        error_log('outside');
    }

    public function run(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->outside();
        return strlen($this->value);
    }
}

final class HandedOutMethod
{
    private ?string $value = null;

    public function handOut(): \Closure
    {
        return $this->clear(...);
    }

    private function clear(): void
    {
        $this->value = null;
    }

    private function outside(): void
    {
        error_log('outside');
    }

    public function run(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->outside();
        return strlen($this->value);
    }
}

final class WritingClosure
{
    private ?string $value = null;

    public function handOut(): \Closure
    {
        return function (): void {
            $this->value = null;
        };
    }

    private function outside(): void
    {
        error_log('outside');
    }

    public function run(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->outside();
        return strlen($this->value);
    }
}

final class QuietClosure
{
    private ?string $value = null;

    public function handOut(): \Closure
    {
        return function (): int {
            return 1;
        };
    }

    private function outside(): void
    {
        error_log('outside');
    }

    public function run(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->outside();
        return strlen($this->value);
    }
}
