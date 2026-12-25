<?php

class Pool
{
    public function add($host, $tcp_port = 1, $udp_port = \UNKNOWN, $keep = true, $status = true) {}

    public function configure(string $host, $failed = null, $options = null) {}

    #[\Deprecated] public function close() {}

    #[\Deprecated] public const PERSISTENT = 1;

    #[\Deprecated] public function flush() {}
}

#[\Deprecated] const POOL_LEGACY = 1;

function pool_add($pool, $host, $failed) {}

function pool_size($pool, $width = \UNKNOWN, $name = \UNKNOWN, $options = \UNKNOWN, &$count = \UNKNOWN) {}
