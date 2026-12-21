<?php
namespace Inspect\DynamicAssign;
final class Post { public string $title = ''; }
/** @param array<string, mixed> $attributes */
function props(Post $post, array $attributes): string {
    foreach ($attributes as $__key => $__value) {
        $$__key = $$__key ?? $__value;
    }
    return $post->title;
}
function named(Post $post, string $k, int $v): string {
    $$k = $v;
    return $post->title;
}
function coalesced(Post $post, string $k): string {
    $$k = $$k ?? 1;
    return $post->title . $k;
}
