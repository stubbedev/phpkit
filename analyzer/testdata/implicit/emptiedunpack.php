<?php

namespace EmptiedUnpack;

final class Deferring
{
    /** @var list<list<mixed>> */
    private array $deferred = [];

    public function dispatch(string|object $event, mixed $payload = []): void
    {
    }

    public function defer(callable $callback): mixed
    {
        $this->deferred = [];
        $result = $callback();
        foreach ($this->deferred as $args) {
            $this->dispatch(...$args);
        }
        return $result;
    }
}
