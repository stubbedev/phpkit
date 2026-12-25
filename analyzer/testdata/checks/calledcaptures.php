<?php

/**
 * @param callable(callable(int): void, callable(string): void): void $settle
 *
 * @return array{state: 'done', value: int}|array{state: 'failed', reason: string}|array{state: 'open'}
 */
function capturedInspection(callable $settle): array
{
    $result = null;
    $held = static function () use (&$result): ?array {
        return $result;
    };
    $settle(
        static function (int $value) use (&$result): void {
            $result = ['state' => 'done', 'value' => $value];
        },
        static function (string $reason) use (&$result): void {
            $result = ['state' => 'failed', 'reason' => $reason];
        },
    );

    return $held() ?? ['state' => 'open'];
}

function capturedOnce(): string
{
    $name = null;
    $held = static function () use (&$name): ?string {
        return $name;
    };

    return $held() ?? 'none';
}
