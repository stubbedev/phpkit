<?php

use Illuminate\Support\Str;

$cache = new ReflectionProperty(Str::class, 'snakeCache');
$before = $cache->getValue();
Str::flushCache();
$made = Str::snake('fooBar', '-');
$held = $cache->getValue();
$cache->setValue(null, ['fooBar' => ['-' => 'from the cache']]);
$read = Str::snake('fooBar', '-');
$cache->setValue(null, $before);

return $made === 'foo-bar' && $held === ['fooBar' => ['-' => 'foo-bar']] && $read === 'from the cache';
