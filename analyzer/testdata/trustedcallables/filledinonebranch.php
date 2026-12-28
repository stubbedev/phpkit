<?php

namespace FilledInOneBranch;

final class Reply
{
}

/** @template TReason */
final class Pool
{
    /** @param array{rejected?: callable(TReason, array-key): mixed, concurrency?: int|(callable(int): int)} $config */
    public function __construct(array $requests, array $config = [])
    {
    }
}

final class Batch
{
    private array $requests = [];

    /** @var (\Closure($this, array<int|string, Reply>): void)|null */
    protected ?\Closure $then = null;

    /** @return array<int|string, Reply> */
    public function send(bool $any): array
    {
        $results = [];
        if ($any) {
            $options = [
                'fulfilled' => function ($result, $key) use (&$results) {
                    $results[$key] = $result;
                    if ($result instanceof Reply) {
                    }
                },
            ];
            new Pool($this->requests, $options);
        }
        if ($this->then !== null) {
            call_user_func($this->then, $this, $results);
        }

        return $results;
    }
}
