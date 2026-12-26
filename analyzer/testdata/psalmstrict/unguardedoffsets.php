<?php

namespace App\UnguardedOffsets;

interface Subscriber
{
    /** @return array<string, string|array{0: string, 1: int}|list<array{0: string, 1?: int}>> */
    public static function events(): array;
}

function removed(Subscriber $subscriber): void
{
    foreach ($subscriber->events() as $event => $params) {
        if (\is_array($params) && \is_array($params[0])) {
            foreach ($params as $listener) {
                echo $event, $listener[0];
            }
        } else {
            remove($event, [$subscriber, \is_string($params) ? $params : $params[0]]);
        }
    }
}

/** @param array<mixed> $listener */
function remove(string $event, array $listener): void
{
    echo $event, \count($listener);
}

/** @param array{0: string, 1: int}|list<array{0: string}> $params */
function refused(array $params): void
{
    if (\is_array($params[0])) {
        return;
    }
    remove('refused', [$params[0]]);
}

/** @param array{0: string, 1: int}|list<array{0: string}> $params */
function accepted(array $params): void
{
    if (\is_array($params[0])) {
        remove('accepted', [$params[0]]);
    }
}

/** @param array{name?: string|int} $options */
function excluded(array $options): void
{
    if (\is_int($options['name'])) {
        return;
    }
    remove('excluded', [$options['name']]);
}

/** @param array{name?: string|int} $options */
function named(array $options): void
{
    if (!\is_string($options['name'])) {
        return;
    }
    remove('named', [$options['name']]);
}

/** @param array{name?: string|null} $options */
function known(array $options): void
{
    if (\array_key_exists('name', $options) && $options['name'] === null) {
        remove('known', [$options['name']]);
    }
}

/** @param array{name?: string|null} $options */
function defaulted(array $options): void
{
    if (($options['name'] ?? null) === null) {
        $options['name'] = null;
    }
    remove('defaulted', [$options['name']]);
}

/** @param array{name?: string|null} $options */
function repeated(array $options): void
{
    if ($options['name'] === null) {
        remove('repeated', [$options['name'], $options['name'] ?? 'none', isset($options['name'])]);
    }
}
