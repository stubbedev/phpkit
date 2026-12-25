<?php

class Pool
{
    public function add($host, $tcp_port = 1, $udp_port = \UNKNOWN, $keep = true, $status = true) {}

    public function configure(string $host, $failed = null, $options = null) {}
}

function pool_add($pool, $host, $failed) {}
