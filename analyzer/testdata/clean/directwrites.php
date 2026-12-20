<?php

namespace DirectWrites;

final class Registry
{
    public function __construct(public object $owner)
    {
    }
}

final class Kept
{
    private ?string $value = null;

    public function clear(): void
    {
        $this->value = null;
    }

    private function register(): Registry
    {
        error_log('register');
        return new Registry($this);
    }

    public function run(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $registry = $this->register();
        return strlen($this->value) + count([$registry]);
    }
}
