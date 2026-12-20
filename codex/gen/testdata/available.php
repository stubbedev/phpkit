<?php

function kept(): int {}

/**
 * @removed 7.0
 */
function dropped_removed(): int {}

/**
 * @removed 5.4
 */
define('DROPPED_CONSTANT', 1);

define('KEPT_CONSTANT', 1);

class KeptClass
{
    /**
     * @removed 8.0
     */
    public function droppedMethod(): void {}

    public function keptMethod(): void {}
}

#[Since('9.0')]
function dropped_since_future(): int {}

#[Until('9.0')]
function kept_until_future(): int {}

#[\JetBrains\PhpStorm\Internal\PhpStormStubsElementAvailable(from: '9.0')]
function dropped_from_future(): int {}

#[\JetBrains\PhpStorm\Internal\PhpStormStubsElementAvailable(to: '9.0')]
function kept_to_future(): int {}

class object {}
