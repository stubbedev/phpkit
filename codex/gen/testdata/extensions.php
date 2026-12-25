<?php

/**
 * @method clone()
 * @method Handle copy()
 */
class Handle
{
    public const LASTING = 1;

    /**
     * @since 8.1
     */
    public const LATER = 2;

    /**
     * @var bool
     * @since 8.4
     */
    public $later;

    /**
     * @throws HandleException
     */
    public function lasting(): int {}

    /**
     * @throws HandleException
     * @since 8.1
     */
    public function later(): int {}

    /**
     * @removed 8.0
     */
    public function withdrawn() {}

    /**
     * @deprecated 8.1 use lasting() instead
     */
    public function retired(): int {}

    #[\JetBrains\PhpStorm\Deprecated('use LASTING instead', since: '8.2')]
    public const RETIRED = 3;
}

/**
 * @deprecated 8.0
 */
define('HANDLE_RETIRED', 1);

define('HANDLE_LASTING', 2);

#[\JetBrains\PhpStorm\Deprecated(since: '5.4')]
function handle_retired(): int {}

#[\JetBrains\PhpStorm\Deprecated(since: '9.0')]
function handle_retiring(): int {}

class HandleException extends Exception
{
}
