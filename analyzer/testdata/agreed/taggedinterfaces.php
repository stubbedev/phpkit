<?php
namespace Agreed\Taggedinterfaces;

/** @property string $name */
interface Named { public function label(): string; }

/** @property string $name */
interface Reading { public function __get(string $name): mixed; }

#[\AllowDynamicProperties]
class Loose {}

/**
 * @property string $name
 * @phpstan-require-extends Loose
 */
interface Loosened {}

final class Held implements Named
{
    public string $name = 'held';

    public function label(): string { return $this->name; }
}

/** @property string $name */
class Tagged {}

/** @property string $name */
#[\AllowDynamicProperties]
class Dynamic {}

class Below extends Dynamic {}

/** @property int $size */
class Magic
{
    public function __get(string $name): int { return \strlen($name); }
}

/** @property string $name */
class Crate extends \stdClass {}

class Model { private int $attributes = 0; }

/** @property-read array<string, string> $attributes */
final class Post extends Model {}

abstract class Base { public string $name = 'base'; }

function promised(Named $n, Tagged $t): string
{
    return $n->name . $t->name;
}

function written(Named $n, Tagged $t): void
{
    $n->name = 'n';
    $t->name = 't';
}

function read(Reading $r, Loosened $l, Held $h, Dynamic $d, Below $b, Magic $m, Crate $c): void
{
    \Agreed\shown($r->name);
    \Agreed\shown($l->name);
    \Agreed\shown($h->name);
    \Agreed\shown($d->name);
    \Agreed\shown($b->name);
    \Agreed\shown($m->size);
    \Agreed\shown($c->name);
}

function set(Dynamic $d, Below $b, Crate $c): void
{
    $d->name = 'd';
    $b->name = 'b';
    $c->name = 'c';
}

function mistaken(Dynamic $d): void
{
    $d->name = 5;
}

function narrowed(Named $n): string
{
    return $n instanceof Held ? $n->name : $n->label();
}

function intersected(Named&Base $n): string
{
    return $n->name;
}

function asked(Named $n): bool
{
    return isset($n->name);
}

function hidden(Post $post): void
{
    echo $post->attributes;
}
