<?php
namespace Agreed\Substitutecharacters;
function kept(string $s): string {
    $before = \mb_substitute_character();
    \Agreed\shown($before);
    mb_substitute_character(0xFFFD);
    $s = \mb_convert_encoding($s, 'UTF-8', 'UTF-8');
    \mb_substitute_character($before);
    return $s;
}
function set(int|string|null $c): void {
    \Agreed\shown(\mb_substitute_character('none'));
    \Agreed\shown(\mb_substitute_character(null));
    \Agreed\shown(\mb_substitute_character($c));
}
