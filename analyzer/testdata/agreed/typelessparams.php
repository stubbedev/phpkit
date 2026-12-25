<?php
namespace Agreed\Typelessparams;
class Zz {
    /**
     * @param $t Element to fill hole with
     * @param $i How many forward to advance hole
     * @return int Original contents of new hole, i away
     */
    public function advance($t, $n) { return 1; }
    /**
     * @param string $i How many forward to advance hole
     */
    public function b($t, $n): int { return 1; }
    /**
     * @param PEAR_ErrorStack
     * @param array
     * @param string|false Pre-generated error message template
     */
    public static function msg(&$stack, $err, $template = false): void { }
}
