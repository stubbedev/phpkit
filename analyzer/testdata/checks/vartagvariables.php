<?php
namespace Checks\VarTags;
/** @var int $top */
echo 1;
class C {
    private int $p = 0;
    public function m(array $arr, int $i): int {
        /** @var int $no */
        echo 1;
        /** @var int $no */
        $x = $arr['a'];
        /** @var int $i */
        $y = $arr['a'];
        /** @var int $z */
        $z = $arr['a'];
        /** @var int $q, $r */
        $z = $arr['a'];
        /**
         * @var int $no
         * @var int $no2
         */
        $w = $arr['b'];
        /** @var int $no */
        [$a, $b] = $arr;
        /** @var int $a */
        [$a, $b] = $arr;
        /** @var int $c */
        ['k' => $c, 'l' => [$d, $e]] = $arr;
        /** @var int $e2 */
        ['k' => $c, 'l' => [$d, $e2]] = $arr;
        /** @var int $no */
        $this->p = 1;
        /** @var int $v */
        foreach ($arr as $k => $v) { echo $v; }
        /** @var int $no */
        foreach ($arr as $k => $v) { echo $v; }
        /** @var int $arr */
        foreach ($arr as $k => $v) { echo $v; }
        /** @var int $i */
        foreach ($arr as $k => $v) { echo $v; }
        /** @var int $v3 */
        foreach ($arr as [$v2, $v3]) { echo $v3; }
        /** @var int $s */
        static $s = 1;
        /** @var int $no */
        static $s2 = 1;
        /** @var int $g */
        global $g;
        /** @var int $no */
        global $g3;
        /** @var int $no */
        if ($i) { echo 2; }
        /** @var int $no */
        while ($i > 3) { $i--; }
        /** @var self $this */
        echo 5;
        if ($i) { $may = 1; }
        /** @var int $may */
        echo 6;
        /** @var int $no */
        $arr[] = 1;
        /** @var int $no */
        $i += 1;
        /** @var int $no */
        $f = function () { 
            /** @var int $i */
            return 1; };
        /** @var int $no */
        $f();
        /** @var int $new */
        \preg_match('/a/', 'a', $new);
        /** @var int $no Description */
        try { echo 1; } catch (\Exception $e) { }
        /** @var int $no */
        unset($f);
        /** @var int $no */
        return $i;
    }
    public static function s(): void {
        /** @var self $this */
        echo 5;
        /** @var int $last */
    }
}
function ex(array $a): void {
    extract($a);
    /** @var int $no */
    echo 1;
    /** @var int $_GET */
    echo 1;
}
