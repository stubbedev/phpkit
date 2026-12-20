<?php

namespace AnonymousLetOut;

final class Registered
{
    private ?string $value = null;

    public function clear(): void
    {
        $this->value = null;
    }

    private function register(): void
    {
        error_log((new class($this) {
            public function __construct(public object $owner)
            {
            }
        })::class);
    }

    public function run(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->register();
        return strlen($this->value);
    }
}
