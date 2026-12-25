<?php
namespace MixedReferences;

class A
{
    /** @param mixed $m */
    public function one($m, string $k): void
    {
        $c =& $m[$k];
        echo gettype($c);
    }

    /** @param mixed $m */
    public function two($m, string $k): void
    {
        $c =& $m[$k]['b'];
        echo gettype($c);
    }

    /** @param array<string, mixed> $m */
    public function three(array $m, string $k): void
    {
        $c =& $m[$k]['b'];
        echo gettype($c);
    }

    /** @param array<string, mixed> $m */
    public function four(array $m, string $k): void
    {
        $c =& $m[$k];
        echo gettype($c);
        $c =& $c['x'];
        echo gettype($c);
    }

    /** @param mixed $m */
    public function five($m, string $k): void
    {
        if (!isset($m[$k])) {
            $m[$k] = [];
        }
        $c =& $m[$k];
        echo gettype($c);
    }

    /** @param mixed $m */
    public function six($m, string $k): void
    {
        foreach ([1, 2] as $_) {
            if (!isset($m[$k])) {
                $m[$k] = [];
            }
            $m =& $m[$k];
        }
        echo gettype($m);
    }

    /** @param mixed $m */
    public function eight($m, string $k): void
    {
        foreach ($m[$k] as &$v) {
            $v = 1;
        }
        $f = function (mixed &$z): void { $z = 1; };
        $f($m[$k]);
        preg_match('/a/', 'a', $m['x']);
    }

    /** @return mixed */
    public function &nine(mixed &$m, string $k)
    {
        return $m[$k];
    }
}
