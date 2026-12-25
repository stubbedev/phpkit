<?php
namespace TestedNestedItems;

class TestedTwice
{
    /** @var mixed */
    public $app;

    /** @param mixed $m */
    public function a1($m): void
    {
        if (isset($m['a']) && is_array($m['a'])) {
            echo 1;
        }
    }

    /** @param mixed $m */
    public function a2($m): void
    {
        if (isset($m['a']['b']) && is_array($m['a']['b'])) {
            echo 1;
        }
    }

    /** @param mixed $m */
    public function a3($m): void
    {
        if (isset($m['a']['b']['c']) && is_array($m['a']['b']['c'])) {
            echo 1;
        }
    }

    /** @param mixed $m */
    public function a4($m): void
    {
        if (isset($m['a']['b']) && is_array($m['a'])) {
            echo 1;
        }
    }

    /** @param mixed $m */
    public function a5($m, string $k): void
    {
        if (isset($m[$k]['b']) && is_array($m[$k]['b'])) {
            echo 1;
        }
    }

    /** @param mixed $m */
    public function a6($m, string $k): void
    {
        if (isset($m['b'][$k]) && is_array($m['b'][$k])) {
            echo 1;
        }
    }

    /** @param array<string, mixed> $m */
    public function a7(array $m): void
    {
        if (isset($m['a']['b']) && is_array($m['a']['b'])) {
            echo 1;
        }
    }

    public function a8(): void
    {
        if (isset($this->app['b']) && is_array($this->app['b'])) {
            echo 1;
        }
    }

    public function a9(): void
    {
        if (isset($this->app->config['b']) && is_array($this->app->config['b'])) {
            echo 1;
        }
    }

    /** @param mixed $m */
    public function b1($m): void
    {
        if (!empty($m['a']['b']) && is_array($m['a']['b'])) {
            echo 1;
        }
    }

    /** @param mixed $m */
    public function b2($m): void
    {
        if (isset($m['a']['b'], $m['a']['c']) && is_array($m['a']['b']) && is_array($m['a']['c'])) {
            echo 1;
        }
    }

    /** @param mixed $m */
    public function b3($m): void
    {
        if (isset($m['a']['b']) && is_array($m['a']['b']) && $m['a']['b'] !== []) {
            echo count($m['a']['b']);
        }
    }

    /** @param mixed $m */
    public function b4($m): int
    {
        return isset($m['a']['b']) ? count($m['a']['b']) : 0;
    }

    /** @param mixed $m */
    public function b5($m): bool
    {
        return isset($m['a']['b']) && count($m['a']['b']) > 1;
    }

    /** @param mixed $m */
    public function b6($m): bool
    {
        return !isset($m['a']['b']) || count($m['a']['b']) > 1;
    }

    /** @param mixed $m */
    public function b7($m): bool
    {
        return isset($m['a']) && isset($m['a']['b']) && count($m['a']['b']) > 1;
    }

    /** @param mixed $m */
    public function b8($m): bool
    {
        return is_array($m) && isset($m['a']['b']) && count($m['a']['b']) > 1;
    }

    /** @param array{a: mixed} $m */
    public function b9(array $m): bool
    {
        return isset($m['a']['b']) && count($m['a']['b']) > 1;
    }

    /** @param mixed $m */
    public function c2($m): bool
    {
        return isset($m->x['b']) && count($m->x['b']) > 1;
    }

    /** @param mixed $m */
    public function c3($m): bool
    {
        return isset($m->x['b']['c']) && count($m->x['b']['c']) > 1;
    }

    /** @param mixed $m */
    public function c4($m): bool
    {
        return isset($m['b']['c']) && isset($m['b']['d']) && count($m['b']['d']) > 1;
    }

    /** @param mixed $m */
    public function c5($m): bool
    {
        return isset($m['b']['c']) && count($m['b']['d']) > 1;
    }
}

class NamedOffsets
{
    const K = 'k';

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f0($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m[0][1]) && f($m[0][1]);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f1($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m[0]['b']) && f($m[0]['b']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f2($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m['b'][0]) && f($m['b'][0]);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f3($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m[$k]['a']['b']) && f($m[$k]['a']['b']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f4($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m['a'][$k]['b']) && f($m['a'][$k]['b']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f5($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m['a']['b'][$k]) && f($m['a']['b'][$k]);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f6($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m[self::K]['b']) && f($m[self::K]['b']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f7($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m['b'][self::K]) && f($m['b'][self::K]);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f8($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m['a']->p['b']) && f($m['a']->p['b']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f9($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m->p->q['b']) && f($m->p->q['b']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f10($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m->p['a']['b']) && f($m->p['a']['b']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f11($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m->p['a'][$k]) && f($m->p['a'][$k]);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f12($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($n['a']['b']['c']) && f($n['a']['b']['c']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f13($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($n['a']['b']) && f($n['a']['b']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f14($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($m['a']->q) && f($m['a']->q);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f16($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($q['a']['b']['c']) && f($q['a']['b']['c']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f17($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($u['a']['b']) && f($u['a']['b']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f18($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($r['a']['b']) && f($r['a']['b']);
    }

    /**
     * @param mixed $m
     * @param array<string, mixed> $n
     * @param \ArrayObject<string, mixed> $o
     * @param array{a: array<string, mixed>} $q
     * @param array|mixed $u
     * @param array<string, mixed>|null $r
     */
    public function f19($m, string $k, array $n, \ArrayObject $o, array $q, $u, ?array $r): bool
    {
        return isset($r['a']['b']['c']) && f($r['a']['b']['c']);
    }
}

/** @param mixed $x */
function f($x): bool { return (bool) $x; }
class LaterTests
{
    /** @param mixed $m */
    public function g1($m, bool $z): bool
    {
        if (isset($m['a']['b']) && $z) {
            return f($m['a']['b']);
        }
        return isset($m['a']['b']) && $z && f($m['a']['b']);
    }

    /** @param mixed $m */
    public function g2($m, bool $z): bool
    {
        if (!isset($m['a']['b']) || $z) {
            return true;
        }
        return f($m['a']['b']);
    }

    /** @param mixed $m */
    public function g3($m): bool
    {
        return isset($m['a']['b']) && f($m['a']['b']) && f($m['a']['b']);
    }

    /** @param mixed $m */
    public function g4($m): bool
    {
        return isset($m['a']['b']) && f($m['a']);
    }

    /** @param mixed $m */
    public function g5($m): bool
    {
        return isset($m['a']['b']) && isset($m['a']['b']) && f($m['a']['b']);
    }

    /** @param mixed $m */
    public function g7($m): bool
    {
        return isset($m['a']['b']) && is_array($m['a']['b']) && isset($m['a']['c']) && f($m['a']['c']);
    }

    /** @param mixed $m */
    public function g8($m): void
    {
        while (isset($m['a']['b']) && f($m['a']['b'])) {
            $m = f($m['a']['b']);
        }
    }

    /** @param mixed $m */
    public function g9($m): void
    {
        if (isset($m['a']['b']) && $m['a']['b'] === 'x') {
            f($m['a']['b']);
        }
    }

    /** @param mixed $m */
    public function h1($m): bool
    {
        return !empty($m['a']) && isset($m['a']['b']) && f($m['a']['b']);
    }

    /** @param mixed $m */
    public function h2($m): bool
    {
        return is_array($m['a']) && isset($m['a']['b']) && f($m['a']['b']);
    }

    /** @param mixed $m */
    public function h3($m): bool
    {
        $x = $m['a'];
        return isset($x['b']['c']) && f($x['b']['c']);
    }
}

class ReadKeys
{
    /** @param array $o */
    public function one(array &$o): void
    {
        foreach (array_keys($o['h']) as $key) {
            unset($o['h'][$key]);
        }
    }

    public function two(array $o): void
    {
        foreach (array_keys($o['h']) as $key) {
            echo gettype($o['h'][$key]);
        }
    }

    public function three(array $o): void
    {
        $k = array_keys($o['h']);
        echo count($k);
        echo gettype($o['h']['a']);
    }

    public function four(array $o): void
    {
        unset($o['h']['a']);
    }

    /** @param mixed $m */
    public function five($m): void
    {
        unset($m['a']);
        unset($m['a']['b']);
    }

    public function six(array $o): void
    {
        $o['h'];
        foreach ($o['h'] as $key => $v) {
            echo gettype($o['h'][$key]);
        }
    }

    public function seven(array $o, string $key): void
    {
        if (array_key_exists($key, $o['h'])) {
            echo gettype($o['h'][$key]);
        }
        echo gettype($o['h'][$key]);
    }

    /** @param mixed $m */
    public function eight($m): void
    {
        foreach (array_keys($m) as $key) {
            echo gettype($m[$key]);
        }
    }

    /** @param mixed $m */
    public function nine($m): void
    {
        foreach ($m as $key => $v) {
            echo gettype($m[$key]);
        }
    }

    /** @param mixed $m */
    public function ten($m): void
    {
        foreach (array_keys($m) as $key) {
            if ($key === 'a') {
                unset($m[$key]);
            }
        }
    }
}
