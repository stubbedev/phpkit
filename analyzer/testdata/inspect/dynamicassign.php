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
function kept(Post $post, ?Post $maybe, string $k, int $v): void {
    $$k = $$k ?? $v;
    echo $post->title, $maybe?->title, $k;
}
function possibly(bool $b, string $k): void {
    if ($b) {
        $late = new Post();
    }
    $$k = $$k ?? 1;
    var_dump($late);
}
function candidates(Post $post, bool $b): void {
    $k = $b ? 'post' : 'other';
    $$k = $$k ?? 1;
    var_dump($post, $other);
}
function exactly(Post $post): void {
    $k = 'post';
    $$k = $$k ?? 1;
    $j = 'missing';
    $$j = $$j ?? 2;
    var_dump($post, $missing);
}
final class Holder {
    public int $size = 0;
    public function own(bool $b, int $n): void {
        $k = $b ? 'this' : 'n';
        $$k = $$k ?? 1;
        echo $this->size, $n;
    }
}
function reassigned(Post $post, string $k, string $j): void {
    $$k = ($k = $j) . $$k;
    var_dump($post);
}
function otherName(Post $post, string $k, string $j): void {
    $$k = $$j ?? 1;
    var_dump($post);
}
function overwritten(Post $post, string $k): void {
    $$k = [$post = 1, $$k];
    var_dump($post);
}
function replaced(Post $post, string $k): void {
    $$k = [replace($post), $$k];
    var_dump($post);
}
/** @param-out int $value */
function replace(mixed &$value): int { return $value = 1; }
function created(Post $post, string $k): void {
    $$k = replace($fresh) + ($$k ?? 1);
    var_dump($fresh);
}
function thrown(?Post $post, string $k): void {
    try {
        $$k = $$k ?? throw new \LogicException();
    } catch (\LogicException) {
        var_dump($post);
        return;
    }
    var_dump($post);
}
function within(Post $post, string $k): void {
    $$k = [fn () => $$k, function () use ($k) { return $$k; }];
    var_dump($post);
}
function lambda(Post $post): \Closure {
    return fn (string $k) => [$$k = $$k ?? 1, $post];
}
function extracted(Post $post, array $data): void {
    extract($data);
    $k = 'name';
    $$k = $$k ?? 1;
    var_dump($name, $post);
}
/** @param array<string, int> $sizes */
function keyed(Post $post, array $sizes): void {
    foreach (['post', 'width'] as $k) {
        $$k = $$k ?? $sizes[$k];
    }
    var_dump($post, $width);
}
function reported(Post $post, string $k): void {
    $$k = $$k ?? $undefined;
    var_dump($post);
}
function emptied(?Post $post): void {
    $k = 'post';
    $$k = $$k ?? new Post();
    var_dump($post);
}
function linked(Post $post, string $k): void {
    $same = &$post;
    $$k = [$same = 1, $$k][1];
    var_dump($post);
}
