<?php

namespace Mixedarrays;

final class P
{
}

/** @param array $c */
function a($c, $l): void
{
    foreach (array_filter($c['x'], fn ($n) => $n !== 1) as $v) {
        echo $v->x;
    }
    foreach (array_values($c['x']) as $v) {
        echo $v->x;
    }
    foreach (array_unique($c['x']) as $v) {
        echo $v->x;
    }
    foreach (array_reverse($c['x']) as $v) {
        echo $v->x;
    }
    foreach (array_slice($c['x'], 1) as $v) {
        echo $v->x;
    }
    foreach (array_diff($c['x'], [1]) as $v) {
        echo $v->x;
    }
    foreach (array_merge($c['x'], $l) as $v) {
        echo $v->x;
    }
    foreach (array_replace($c['x'], $l) as $v) {
        echo $v->x;
    }
    foreach (array_intersect_key($c['x'], $l) as $v) {
        echo $v->x;
    }
    echo array_pop($c['x'])->x;
    echo array_shift($c['x'])->x;
    echo reset($c['x'])->x;
    echo end($c['x'])->x;
    echo current($c['x'])->x;
    echo array_rand($c['x'])->x;
    echo max($c['x'])->x;
    echo max($c['x'], $l)->x;
    echo min($c['x'])->x;
    foreach (iterator_to_array($c['x']) as $v) {
        echo $v->x;
    }
    foreach (array_combine($c['x'], $l) as $v) {
        echo $v->x;
    }
    foreach (array_fill(0, 3, $l) as $v) {
        echo $v->x;
    }
    foreach (array_chunk($c['x'], 2) as $v) {
        echo $v[0]->x;
    }
    foreach (array_map(fn ($q) => $q, $c['x']) as $v) {
        echo $v->x;
    }
    foreach (array_column($c['x'], 'id') as $v) {
        echo $v->x;
    }
    echo array_reduce($c['x'], fn ($q, $z) => $q)->x;
    echo array_find($c['x'], fn ($q) => true)->x;
    echo call_user_func($c['x'])->x;
    foreach (array_udiff($c['x'], $l, fn ($q, $z) => 1) as $v) {
        echo $v->x;
    }
    foreach (array_pad($c['x'], 3, 1) as $v) {
        echo $v->x;
    }
    foreach (array_splice($c['x'], 3, 1) as $v) {
        echo $v->x;
    }
}
