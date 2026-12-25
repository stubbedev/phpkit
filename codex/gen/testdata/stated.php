<?php

class Pool
{
    /**
     * @param int $port
     * @param bool $keep
     * @param bool $status
     * @param callable $failed
     */
    public function add($host, $port = 1, $keep = true, $status = true, ?callable $failed = null) {}

    /**
     * @param callable $failed
     * @param array|null $options
     */
    public function configure(string $host, ?callable $failed = null, ?array $options = null) {}

    /** @deprecated 8.1 */
    public function close() {}

    public const PERSISTENT = 1;

    public function flush() {}
}

define('POOL_LEGACY', 1);

/** @param callable $failed */
function pool_add($pool, $host, callable $failed) {}

/**
 * @param int|null $width
 * @param string $name
 * @param int $count
 */
function pool_size($pool, $width = null, $name = null, ?array $options = null, &$count = null) {}
