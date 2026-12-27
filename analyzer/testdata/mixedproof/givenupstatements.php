<?php
namespace MixedProof\GivenUpStatements;

final class Forms
{
    public function if(array $c, mixed $v): void
    {
        if ($v instanceof Missing) { echo 1; }
        $a = $c['if'] ?? null;
        echo gettype($a);
    }

    public function elseif(array $c, mixed $v): void
    {
        if ($v === 1) { echo 1; } elseif ($v instanceof Missing) { echo 2; }
        $a = $c['elseif'] ?? null;
        echo gettype($a);
    }

    public function elseifAnd(array $c, mixed $v): void
    {
        if ($v === 1) { echo 1; } elseif ($v instanceof Missing && $v->x()) { echo 2; }
        $a = $c['elseifAnd'] ?? null;
        echo gettype($a);
    }

    public function elseif2(array $c, mixed $v): void
    {
        if ($v === 1) { echo 1; } elseif ($v === 2) { echo 2; } elseif ($v instanceof Missing) { echo 2; }
        $a = $c['elseif2'] ?? null;
        echo gettype($a);
    }

    public function elseIfNested(array $c, mixed $v): void
    {
        if ($v === 1) { echo 1; } else if ($v instanceof Missing) { echo 2; }
        $a = $c['elseIfNested'] ?? null;
        echo gettype($a);
    }

    public function whileCond(array $c, mixed $v): void
    {
        while ($v instanceof Missing) { echo 1; break; }
        $a = $c['whileCond'] ?? null;
        echo gettype($a);
    }

    public function whilePlain(array $c, mixed $v): void
    {
        while ($v instanceof Missing) { echo 1; }
        $a = $c['whilePlain'] ?? null;
        echo gettype($a);
    }

    public function doWhile(array $c, mixed $v): void
    {
        do { echo 1; } while ($v instanceof Missing);
        $a = $c['doWhile'] ?? null;
        echo gettype($a);
    }

    public function forCond(array $c, mixed $v): void
    {
        for (; $v instanceof Missing;) { echo 1; }
        $a = $c['forCond'] ?? null;
        echo gettype($a);
    }

    public function matchTrueFirst(array $c, mixed $v): void
    {
        $q = match (true) { $v instanceof Missing => 1, default => 2 }; echo $q;
        $a = $c['matchTrueFirst'] ?? null;
        echo gettype($a);
    }

    public function matchTrueSecond(array $c, mixed $v): void
    {
        $q = match (true) { $v === 1 => 1, $v instanceof Missing => 3, default => 2 }; echo $q;
        $a = $c['matchTrueSecond'] ?? null;
        echo gettype($a);
    }

    public function matchTrueLater(array $c, mixed $v): void
    {
        $q = match (true) { $v === 1, $v instanceof Missing => 3, default => 2 }; echo $q;
        $a = $c['matchTrueLater'] ?? null;
        echo gettype($a);
    }

    public function matchResult(array $c, mixed $v): void
    {
        $q = match (true) { $v === 1 => new Missing(), default => Missing::x() }; echo gettype($q);
        $a = $c['matchResult'] ?? null;
        echo gettype($a);
    }

    public function matchResult1(array $c, mixed $v): void
    {
        $q = match (true) { $v === 1 => Missing::x(), default => 1 }; echo gettype($q);
        $a = $c['matchResult1'] ?? null;
        echo gettype($a);
    }

    public function matchSubject(array $c, mixed $v): void
    {
        $q = match ($v instanceof Missing) { true => 1, default => 2 }; echo $q;
        $a = $c['matchSubject'] ?? null;
        echo gettype($a);
    }

    public function matchValue(array $c, mixed $v): void
    {
        $q = match ($v) { Missing::x() => 1, default => 2 }; echo $q;
        $a = $c['matchValue'] ?? null;
        echo gettype($a);
    }

    public function ternaryElse(array $c, mixed $v): void
    {
        $q = $v === 1 ? 1 : Missing::x(); echo gettype($q);
        $a = $c['ternaryElse'] ?? null;
        echo gettype($a);
    }

    public function ternaryThen(array $c, mixed $v): void
    {
        $q = $v === 1 ? Missing::x() : 1; echo gettype($q);
        $a = $c['ternaryThen'] ?? null;
        echo gettype($a);
    }

    public function ternaryElseCond(array $c, mixed $v): void
    {
        $q = $v === 1 ? 1 : ($v instanceof Missing ? 2 : 3); echo $q;
        $a = $c['ternaryElseCond'] ?? null;
        echo gettype($a);
    }

    public function argument(array $c, mixed $v): void
    {
        echo strlen(Missing::x());
        $a = $c['argument'] ?? null;
        echo gettype($a);
    }

    public function item(array $c, mixed $v): void
    {
        $q = [Missing::x()]; echo count($q);
        $a = $c['item'] ?? null;
        echo gettype($a);
    }

    public function echoed(array $c, mixed $v): void
    {
        echo Missing::x();
        $a = $c['echoed'] ?? null;
        echo gettype($a);
    }

    public function coalesceRight(array $c, mixed $v): void
    {
        $q = $v ?? Missing::x(); echo gettype($q);
        $a = $c['coalesceRight'] ?? null;
        echo gettype($a);
    }

    public function isset(array $c, mixed $v): void
    {
        if (isset($v) && isset(Missing::$x)) { echo 1; }
        $a = $c['isset'] ?? null;
        echo gettype($a);
    }

    public function thrown(array $c, mixed $v): void
    {
        if ($v === 1) { throw Missing::x(); }
        $a = $c['thrown'] ?? null;
        echo gettype($a);
    }

    public function inBlock(array $c, mixed $v): void
    {
        if ($v === 1) { Missing::x(); }
        $a = $c['inBlock'] ?? null;
        echo gettype($a);
    }

    public function interpolated(array $c, mixed $v): void
    {
        echo "a{$c[Missing::x()]}";
        $a = $c['interpolated'] ?? null;
        echo gettype($a);
    }

    public function offset(array $c, mixed $v): void
    {
        $q = $c[Missing::x()]; echo gettype($q);
        $a = $c['offset'] ?? null;
        echo gettype($a);
    }
}

final class Taken
{
    public function takes(Missing $taken, array $c): void
    {
        $a = $c['takes'] ?? null;
        echo gettype($a);
    }
}

final class Inheriting extends Missing
{
    public function inherits(array $c): void
    {
        $a = $c['inherits'] ?? null;
        echo gettype($a);
    }
}
