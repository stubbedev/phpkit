<?php

namespace PartlyMixed;

function f(mixed $m): void {}

class Items
{
    /** @var array<string, mixed> */
    private array $data = [];
    private static array $cache = [];

    /** @param array<string, mixed> $l */
    public function isset(array $l, mixed $m, bool $b): void { $p = $b ? $l : $m; if (isset($p['a'])) { f($p['a']); } else { f($p['a']); } }
    /** @param array<string, mixed> $l */
    public function empty(array $l, mixed $m, bool $b): void { $p = $b ? $l : $m; if (empty($p['a'])) { f($p['a']); } else { f($p['a']); } }
    /** @param array<string, mixed> $l */
    public function truthy(array $l, mixed $m, bool $b): void { $p = $b ? $l : $m; if (!$p['a']) { f($p['a']); } else { f($p['a']); } }
    /** @param array<string, mixed> $l */
    public function conjoined(array $l, mixed $m, bool $b): void { $p = $b ? $l : $m; if (isset($p['a']) && $b) { f($p['a']); } else { f($p['a']); } }
    /** @param array<string, mixed> $l */
    public function alternatives(array $l, mixed $m, bool $b): void { $p = $b ? $l : $m; if (empty($p['a']) || $b) { f($p['a']); } else { f($p['a']); } }
    /** @param array<string, mixed> $l */
    public function missing(array $l, mixed $m, bool $b, string $k): void { $p = $b ? $l : $m; if (!isset($p[$k])) { return; } f($p[$k]); }
    /** @param array<string, mixed> $l */
    public function missingLiteral(array $l, mixed $m, bool $b): void { $p = $b ? $l : $m; if (!isset($p['a'])) { return; } f($p['a']); }
    /** @param array<string, mixed> $l */
    public function hollow(array $l, mixed $m, bool $b, string $k): void { $p = $b ? $l : $m; if (empty($p[$k])) { return; } f($p[$k]); }
    /** @param array<string, mixed> $l */
    public function several(array $l, mixed $m, bool $b, string $k): void { $p = $b ? $l : $m; if (!isset($p[$k], $p['a'])) { return; } f($p[$k]); }

    public function wholly(mixed $m, bool $b): void { $p = $m; if (isset($p['a'])) { f($p['a']); } else { f($p['a']); } }

    public function underVariable(string $r, string $f, bool $b, array $c): void { if ($b) { $c[$r] = [$r, []]; } $d = $c[$r][1]; if (isset($d[$f])) { f($d[$f]); } }
    public function underLiteral(string $f, bool $b, array $c): void { if ($b) { $c['a'] = [$f, []]; } $d = $c['a']; if (isset($d[$f])) { f($d[$f]); } }
    public function cached(string $r, string $f, bool $b): void { if ($b) { self::$cache[$r] = [$r, []]; } $d = self::$cache[$r][1]; if (isset($d[$f])) { f($d[$f]); } }

    public function descended(string $k, array $keys): void
    {
        $v =& $this->data;
        foreach ($keys as $key) {
            if (!isset($v[$key])) {
                $v[$key] = [];
            }
            $v =& $v[$key];
        }
        if (!is_array($v[$k])) {
            $v[$k] = [$v[$k]];
        }
    }

    public function read(string $k, mixed $m): void
    {
        $v = $this->data;
        while (rand(0, 1)) {
            $v = $m;
        }
        if (isset($v[$k])) {
            f($v[$k]);
        }
    }
}

/** @param array<string, mixed> $l */
function writtenMissing(array $l, mixed $m, bool $b): void { $p = $b ? $l : $m; if (empty($p['a'])) { $p['a'] = 1; } f($p['a']); }

/** @template T */
interface Box
{
    /** @return T|null */
    public function found();
    /** @return mixed|array<string, int> */
    public function either();
}
/** @param Box<mixed> $box */
function substituted(Box $box, string $k): void { $v = $box->found(); if (isset($v[$k])) { f($v[$k]); } }
/** @param Box<mixed> $box */
function documented(Box $box, string $k): void { $v = $box->either(); if (isset($v[$k])) { f($v[$k]); } }
/** @param \ArrayAccess<string, mixed> $object */
function accessed(\ArrayAccess $object, string $k): void { $v = $object['a']; if (isset($v[$k])) { f($v[$k]); } }
