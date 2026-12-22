<?php
namespace Mixedcoalesce;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
final class Box { public int $n = 0; public function m(): int { return 1; } }
final class Un
{
    /** @param array $a @param object $o */
    public function coalesce(array $a, object $o, Box $b, mixed $m, \Closure $c, callable $f, string $name, ?\Closure $nc): void
    {
        show($a['k'] ?? null);
        show($a['k'] ?? 'x');
        show($a['k']['j'] ?? 1);
        show($o->p ?? 1);
        show($m['x'] ?? 1);
        show($m->x ?? 1);
        show($b->{$name});
        show($b->{$name}());
        show($b->{'n'});
        show($b->{'m'}());
        show($b::{$name}());
        show($b::$$name);
        show($o->foo);
        show($o->foo());
        show($c());
        show($f());
        show($m());
        show($name());
        show($m::class);
        show($o::class);
        show($b::class);
        show($m::X);
        show($name::X);
        show($name::run());
        show($name::$p);
        show(new $name);
        show(new $m);
        show($m->foo());
        show(include 'x.php');
        show(eval('return 1;'));
        show($c->bindTo($this, static::class));
        show($nc->bindTo($this, static::class));
        show($nc?->bindTo($this, static::class));
        show($c->bind($c, $this));
        show(\Closure::bind($c, $this));
        show($c->call($this, 1));
        show($c->__invoke());
        show($f->call($this));
        show($name[0]);
        show(array_map($c, [1, 2]));
    }
    public function unknown(Nope $n, Box $b): void
    {
        show($n->foo());
        show($n->foo);
        show(new Nope());
        show(Nope::foo());
        show(Nope::FOO);
        show(Nope::$foo);
        show(nofn());
        show(NOCONST);
        show($n->foo()->bar());
        echo 'a'.$n->foo();
        echo 'a'.$n->foo;
        echo 'a'.Nope::foo();
        echo 'a'.$b->nope();
        echo 'a'.nofn();
        echo $n->foo();
        strlen($n->foo());
        strlen(nofn());
        strlen($b->nope());
        strlen(NOCONST);
        strlen(Nope::FOO);
        $x = $n->foo(); $x['a']; $x->b; $x->c();
        foreach ($n->foo() as $v) { show($v); }
        [$p, $q] = $n->foo(); show($p);
        $y = $n->foo() + 1; show($y);
        show($x['a']);
        show((string) $n->foo());
        show(-$n->foo());
    }
    public function gen(): \Generator { $x = yield 1; show($x); $y = yield from $this->gen(); show($y); }
    public function gen2(): iterable { $x = yield 1; show($x); }
    public function gen3() { $x = yield 1; show($x); }
    /** @param object|array $m */
    public function arr($m, array $a, \ArrayAccess $aa): void
    {
        show($m['x']);
        show($aa['x']);
        show($a[1][2]);
        [$x, [$y]] = $a; show($x); show($y);
        ['a' => $z] = $aa; show($z);
        [$i] = $m; show($i);
    }
}
