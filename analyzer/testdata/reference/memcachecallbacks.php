<?php

namespace MemcacheCallbacks;

function accepted(\Memcache $cache, \MemcachePool $pool): void
{
    $cache->addServer('h', 1, true, 1, 1.0, 15, true, null);
    $cache->addServer('h', 1, true, 1, 1, 15, true, 'strlen');
    $cache->setServerParams('h', 1, 1, 15, true, null);
    $cache->setFailureCallback(null);
    $pool->addServer('h', 1, 0, true, 1, 1.0, 15, true);
    memcache_add_server($cache, 'h', 1, true, 1, 1.0, 15, true, null);
    memcache_set_server_params($cache, 'h', 1, 1, 15, true, null);
}

function refused(\Memcache $cache): void
{
    $cache->addServer('h', 1, 1, true, 1, 15, true, 'nope');
    $cache->setServerParams('h', 1, 1, 15, true, 'nope');
    memcache_add_server($cache, 'h', 1, 0, true, 1, 1, 15, true);
    memcache_set_server_params($cache, 'h', 1, 1, 15, true, 'nope');
}
