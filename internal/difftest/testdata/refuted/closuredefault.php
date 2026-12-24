<?php

$default = static fn (): string => 'fallback';
$collection = new \Illuminate\Support\Collection();
$lazy = new \Illuminate\Support\LazyCollection();
$none = static fn (): bool => false;
$jar = new \Illuminate\Cookie\CookieJar();
$jar->queue('kept', 'value');

return \Illuminate\Support\Arr::first([], null, $default) === 'fallback'
    && \Illuminate\Support\Arr::first([1], $none, $default) === 'fallback'
    && \Illuminate\Support\Arr::first(new \ArrayIterator([]), null, $default) === 'fallback'
    && \Illuminate\Support\Arr::first(new \ArrayIterator([1]), $none, $default) === 'fallback'
    && \Illuminate\Support\Arr::last(null, null, $default) === 'fallback'
    && \Illuminate\Support\Arr::last([], null, $default) === 'fallback'
    && \Illuminate\Support\Arr::last([1], $none, $default) === 'fallback'
    && $collection->first(null, $default) === 'fallback'
    && $collection->last(null, $default) === 'fallback'
    && $collection->get('missing', $default) === 'fallback'
    && $collection->getOrPut('missing', $default) === 'fallback'
    && $lazy->first(null, $default) === 'fallback'
    && $lazy->first($none, $default) === 'fallback'
    && $lazy->last(null, $default) === 'fallback'
    && $lazy->get('missing', $default) === 'fallback'
    && $jar->queued('missing', $default) === 'fallback'
    && $jar->queued('kept', $default, '/elsewhere') === 'fallback'
    && when(true, $default) === 'fallback'
    && when(false, null, $default) === 'fallback';
