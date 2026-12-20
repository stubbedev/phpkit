<?php

namespace {

function exit(string|int $status = 0): never {}

/**
 * @throws \ValueError if the value is out of range
 */
function present_thrower(int $value): int {}

/**
 * @throws Random\RandomException
 * @throws TypeError
 */
function present_namespaced(): int {}

function present_silent(): void {}

/**
 * @throws \ValueError
 */
#[\JetBrains\PhpStorm\Internal\PhpStormStubsElementAvailable(from: '8.0')]
function present_since_eight(): void {}

/**
 * @throws \ValueError
 */
function absent_thrower(): void {}

}
