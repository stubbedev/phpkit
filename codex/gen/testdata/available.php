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
