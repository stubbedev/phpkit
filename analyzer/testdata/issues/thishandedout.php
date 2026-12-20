<?php

namespace ThisHandedOut;

final class DynamicCallee
{
    private ?string $value = null;

    private function hand(callable $callback): void
    {
        $callback($this);
    }

    public function run(callable $callback): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->hand($callback);
        return strlen($this->value);
    }
}

final class NamedCallee
{
    private ?string $value = null;

    private function hand(): void
    {
        handle($this);
    }

    public function run(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->hand();
        return strlen($this->value);
    }
}

function handle(object $object): void
{
    error_log($object::class);
}

final class Registry
{
    public function __construct(public object $owner)
    {
    }
}

final class Registered
{
    private ?string $value = null;

    public function clear(): void
    {
        $this->value = null;
    }

    private function register(): void
    {
        error_log(new Registry($this)::class);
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

final class Created
{
    private ?string $value = null;

    public function clear(): void
    {
        $this->value = null;
    }

    private function create(): void
    {
        error_log(new Registry(new \stdClass())::class);
    }

    public function run(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->create();
        return strlen($this->value);
    }
}
