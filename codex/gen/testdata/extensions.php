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
}

class HandleException extends Exception
{
}
