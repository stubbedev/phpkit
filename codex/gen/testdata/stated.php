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
}

/** @param callable $failed */
function pool_add($pool, $host, callable $failed) {}
