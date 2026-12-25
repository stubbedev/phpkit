<?php

function anything(object $value): int {}
function clock(): int {}
function clears(): void {}
function copies($from, $to): int {}
function decodes($value): mixed {}
function encodes($value): string {}
function every($first, $second): bool {}
function fills(array &$array): bool {}
/** @param string $key */
function gets($key) {}
function length($value): int {}
function maps(callable $callback, array $items): array {}
function mapped($value) {}
function matches($value, &$found = null) {}
function prints($value): void {}
/** @param resource $handle */
function opens($handle): bool {}
/** @param string $key */
function puts($key, $value) {}
function reads($handle = null): string {}
function resets($socket = null): void {}
/** @param string $key */
function sets(string $key, $value): bool {}
function sorts(array &$array): bool {}
function steps(): int {}
function unlisted($value): void {}
function writes($value): int {}
