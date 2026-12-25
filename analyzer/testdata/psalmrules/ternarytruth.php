<?php
class TernaryTruth {
    public ?string $p = null;
    /** @param array<string,string> $m */
    public function a(?string $a, array $m, string $s, bool $b, ?TernaryTruth $o, mixed $x): void {
        if (($a ?? null) ?: $s) { echo 1; }
        echo ($b ? $a : null) ?: 'x';
        echo ($s === '' ? $a : $s) ?: 'x';
        echo ($a ?: get_cfg_var('x')) ?: 'x';
        echo ($a ?: ini_get('x')) ?: 'x';
        echo ($o ? $o->p : null) ?: 'x';
        if (!($b ? $a : null)) { echo 1; }
        if ($b ? $a : null) { echo 1; }
        if ($b ? $a : false) { echo 1; }
        if (!($b ? $s : null)) { echo 1; }
        if (!($o instanceof TernaryTruth ? $b : $a)) { echo 1; }
        if (($b ? $a : null) && $s) { echo 1; }
        echo ($b ? $s : null) ?: 'x';
        echo ($b ? parse_url($s, PHP_URL_PATH) : null) ?: 'x';
    }
}
