<?php

declare(strict_types=1);

namespace UndeclaredKeys;

final class Pool
{
    /** @var array{rejected?: callable(int): mixed} */
    public array $handlers = [];

    /** @param array{rejected?: callable(int): mixed} $handlers */
    public function __construct(array $handlers)
    {
        $this->handlers = $handlers;
    }

    public function reject(int $reason): void
    {
        if (isset($this->handlers['rejected'])) {
            $this->handlers['rejected']($reason);
        }
    }
}

/** @param array{rejected?: callable(int): mixed, ...<string, callable(string): mixed>} $handlers */
function unsealed(array $handlers): void
{
    echo count($handlers);
}

/** @return list<string> */
function sent(): array
{
    $results = [];
    (new Pool(['fulfilled' => static function ($result) use (&$results) {
        if (is_string($result)) {
            $results[] = $result;
        }
    }]))->reject(1);

    return $results;
}

/** @return list<string> */
function rest(): array
{
    $results = [];
    unsealed(['other' => static function ($result) use (&$results): void {
        $results[] = strrev($result);
    }]);

    return $results;
}

/** @return list<string> */
function named(string $key): array
{
    $results = [];
    (new Pool([$key => static function ($result) use (&$results) {
        if (is_string($result)) {
            $results[] = $result;
        }
    }]))->reject(1);

    return $results;
}

/** @return list<string> */
function assigned(Pool $pool): array
{
    $results = [];
    $pool->handlers = ['fulfilled' => static function ($result) use (&$results) {
        if (is_string($result)) {
            $results[] = $result;
        }
    }];

    return $results;
}

/** @return array{first: callable(int): string, second: callable(string): string} */
function returned(): array
{
    return ['first' => static fn ($number) => dechex($number), 'second' => static fn ($text) => strrev($text)];
}

/** @return array{callable(int): string, callable(string): string} */
function counted(): array
{
    return [static fn ($number) => dechex($number), static fn ($text) => strrev($text)];
}
