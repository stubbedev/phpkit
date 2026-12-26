<?php

declare(strict_types=1);

namespace RefusedByMethods;

function rolled(\IntlCalendar $calendar, int $by): void
{
    $calendar->roll(1, $by);
    intlcal_roll($calendar, 1, $by);
}

/** @param int<-5, 5> $by */
function rolledALittle(\IntlCalendar $calendar, int $by): void
{
    $calendar->roll(1, $by);
    intlcal_roll($calendar, 1, $by);
}

/** @param array<mixed> $given */
function connected(\MemcachePool $pool, array $given): void
{
    $pool->connect('localhost', 11211, 0, $given);
}

function connectedByNumbers(\MemcachePool $pool, int $port): void
{
    $pool->connect('localhost', $port, 0, true, 1, 1, 15);
}

/** @throws \ImagickException */
function factorsOfObjects(\Imagick $image, \stdClass $factor): void
{
    $image->setSamplingFactors([$factor]);
}

/** @throws \ImagickException */
function factorsOfNumbers(\Imagick $image, float $factor): void
{
    $image->setSamplingFactors([$factor, 1, '2']);
}

/** @throws \ImagickDrawException */
function polygonOfObjects(\ImagickDraw $drawing, \stdClass $at): void
{
    $drawing->polygon([['x' => $at, 'y' => 1], ['x' => 1, 'y' => 2], ['x' => 2, 'y' => 2]]);
}

/** @throws \ImagickDrawException */
function polygonOfNumbers(\ImagickDraw $drawing, int $at): void
{
    $drawing->polygon([['x' => $at, 'y' => 1], ['x' => 1, 'y' => 2], ['x' => 2, 'y' => 2]]);
}

/** @param array<mixed> $keys */
function cachedByAnything(\Memcached $cache, array $keys, \stdClass $option): void
{
    $cache->getMulti($keys);
    $cache->getMultiByKey('server', $keys);
    $cache->getDelayed($keys);
    $cache->getDelayedByKey('server', $keys);
    $cache->deleteMulti($keys);
    $cache->deleteMultiByKey('server', $keys);
    $cache->setOption(\Memcached::OPT_COMPRESSION, $option);
}

/** @param list<int|string> $keys */
function cachedByNames(\Memcached $cache, array $keys): void
{
    $cache->getMulti($keys);
    $cache->getMultiByKey('server', $keys);
    $cache->getDelayed($keys);
    $cache->getDelayedByKey('server', $keys);
    $cache->deleteMulti($keys);
    $cache->deleteMultiByKey('server', $keys);
    $cache->setOption(\Memcached::OPT_COMPRESSION, false);
}

function rowOfObjects(\Swoole\Table $table, \stdClass $cell): void
{
    $table->set('key', ['a' => $cell]);
}

function rowOfNumbers(\Swoole\Table $table, int $cell): void
{
    $table->set('key', ['a' => $cell]);
}
