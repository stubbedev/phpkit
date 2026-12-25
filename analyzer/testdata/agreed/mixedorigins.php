<?php
namespace MixedOrigins;

class Holder
{
    public mixed $value;
}

function untyped($given)
{
    return $given;
}

function declared(): mixed
{
    return 1;
}

function joined1(bool $b, array $rows, Holder $o): void { if ($b) { $z = untyped(1); } else { $z = declared(); } echo trim($z); }
function joined2(bool $b, array $rows, Holder $o): void { if ($b) { $z = declared(); } else { $z = untyped(1); } echo trim($z); }
function joined3(bool $b, array $rows, Holder $o): void { $z = declared(); if ($b) { $z = untyped(1); } echo trim($z); }
function joined4(bool $b, array $rows, Holder $o): void { $z = untyped(1); if ($b) { $z = declared(); } echo trim($z); }
function joined5(bool $b, array $rows, Holder $o): void { $z = untyped(1); while ($b) { $z = declared(); $b = untyped(1); } echo trim($z); }
function joined6(bool $b, array $rows, Holder $o): void { $z = declared(); while ($b) { $z = untyped(1); $b = untyped(1); } echo trim($z); }
function joined7(bool $b, array $rows, Holder $o): void { $z = $b ? untyped(1) : declared(); echo trim($z); }
function joined8(bool $b, array $rows, Holder $o): void { $z = $b ? declared() : untyped(1); echo trim($z); }
function joined9(bool $b, array $rows, Holder $o): void { $z = untyped(1) ?? declared(); echo trim($z); }
function joined10(bool $b, array $rows, Holder $o): void { $z = declared() ?? untyped(1); echo trim($z); }
function joined11(bool $b, array $rows, Holder $o): void { $z = untyped(1) ?: declared(); echo trim($z); }
function joined12(bool $b, array $rows, Holder $o): void { $z = declared() ?: untyped(1); echo trim($z); }
function joined13(bool $b, array $rows, Holder $o): void { $z = match (true) { $b => declared(), default => untyped(1) }; echo trim($z); }
function joined14(bool $b, array $rows, Holder $o): void { $z = match (true) { $b => untyped(1), default => declared() }; echo trim($z); }
function joined15(bool $b, array $rows, Holder $o): void { $q = [declared(), untyped(1)]; $z = $q[$b ? 0 : 1]; echo trim($z); }
function joined16(bool $b, array $rows, Holder $o): void { $q = [untyped(1), declared()]; $z = $q[$b ? 0 : 1]; echo trim($z); }
function joined17(bool $b, array $rows, Holder $o): void { $z = $b ? 1 : declared(); echo trim($z); }
function joined18(bool $b, array $rows, Holder $o): void { $z = $b ? 1 : untyped(1); echo trim($z); }
function joined23(bool $b, array $rows, Holder $o): void { $c = fn () => $b ? untyped(1) : declared(); $z = $c(); echo trim($z); }
function joined24(bool $b, array $rows, Holder $o): void { $c = function () use ($b) { if ($b) { return untyped(1); } return declared(); }; $z = $c(); echo trim($z); }
function joined25(bool $b, array $rows, Holder $o): void { $c = function () use ($b) { if ($b) { return declared(); } return untyped(1); }; $z = $c(); echo trim($z); }
function joined26(bool $b, array $rows, Holder $o): void { $a = [untyped(1)]; $a[] = declared(); $z = $a[$b ? 1 : 0]; echo trim($z); }
function joined30(bool $b, array $rows, Holder $o): void { $z = untyped(1); foreach ($rows as $v) { $z = declared(); } echo trim($z); }
function joined31(bool $b, array $rows, Holder $o): void { $z = declared(); foreach ($rows as $v) { $z = untyped(1); } echo trim($z); }
function joined32(bool $b, array $rows, Holder $o): void { $z = untyped(1); for ($i = 0; $i < untyped(2); $i++) { $z = declared(); } echo trim($z); }
function joined33(bool $b, array $rows, Holder $o): void { $z = declared(); for ($i = 0; $i < untyped(2); $i++) { $z = untyped(1); } echo trim($z); }
function joined34(bool $b, array $rows, Holder $o): void { switch ($rows) { case 1: $z = untyped(1); break; case 2: $z = untyped(2); break; default: $z = declared(); } echo trim($z); }
function joined35(bool $b, array $rows, Holder $o): void { switch ($rows) { case 1: $z = declared(); break; case 2: $z = untyped(2); break; default: $z = untyped(1); } echo trim($z); }
function joined36(bool $b, array $rows, Holder $o): void { switch ($rows) { case 1: $z = untyped(1); break; case 2: $z = declared(); break; default: $z = untyped(1); } echo trim($z); }
function joined37(bool $b, array $rows, Holder $o): void { switch ($rows) { case 1: $z = untyped(1); break; case 2: $z = declared(); break; case 3: $z = untyped(1); break; } echo trim($z); }
function joined38(bool $b, array $rows, Holder $o): void { switch ($rows) { case 1: $z = untyped(1); break; case 2: $z = untyped(1); break; case 3: $z = declared(); break; } echo trim($z); }
function joined39(bool $b, array $rows, Holder $o): void { if ($b) { $z = untyped(1); } elseif ($rows) { $z = declared(); } else { $z = untyped(2); } echo trim($z); }
function joined40(bool $b, array $rows, Holder $o): void { if ($b) { $z = untyped(1); } elseif ($rows) { $z = untyped(1); } else { $z = declared(); } echo trim($z); }
function joined41(bool $b, array $rows, Holder $o): void { if ($b) { $z = declared(); } elseif ($rows) { $z = untyped(1); } else { $z = untyped(1); } echo trim($z); }
function joined42(bool $b, array $rows, Holder $o): void { $z = declared(); if ($b) { $z = untyped(1); } elseif ($rows) { $z = untyped(1); } echo trim($z); }
function joined43(bool $b, array $rows, Holder $o): void { try { $z = untyped(1); } catch (\Exception $e) { $z = declared(); } echo trim($z); }
function joined44(bool $b, array $rows, Holder $o): void { try { $z = declared(); } catch (\Exception $e) { $z = untyped(1); } echo trim($z); }
function joined45(bool $b, array $rows, Holder $o): void { $z = untyped(1); $b && $z = declared(); echo trim($z); }
function joined46(bool $b, array $rows, Holder $o): void { $z = declared(); $b && $z = untyped(1); echo trim($z); }
function joined47(bool $b, array $rows, Holder $o): void { $z = untyped(1); $b || $z = declared(); echo trim($z); }
function joined48(bool $b, array $rows, Holder $o): void { $z = declared(); $b || $z = untyped(1); echo trim($z); }
function joined49(bool $b, array $rows, Holder $o): void { do { $z = untyped(1); if ($b) { break; } $z = declared(); } while (untyped(1)); echo trim($z); }
function joined50(bool $b, array $rows, Holder $o): void { do { $z = declared(); if ($b) { break; } $z = untyped(1); } while (untyped(1)); echo trim($z); }
function joined51(bool $b, array $rows, Holder $o): void { while (true) { if ($b) { $z = untyped(1); break; } if ($rows) { $z = declared(); break; } } echo trim($z); }
function joined52(bool $b, array $rows, Holder $o): void { while (true) { if ($b) { $z = declared(); break; } if ($rows) { $z = untyped(1); break; } } echo trim($z); }
function joined53(bool $b, array $rows, Holder $o): void { $z = declared(); if ($b) { $z = untyped(1); } if ($rows) { $z = untyped(2); } echo trim($z); }
function joined54(bool $b, array $rows, Holder $o): void { $z = untyped(1); $b ? $z = declared() : null; echo trim($z); }
function joined55(bool $b, array $rows, Holder $o): void { $z = declared(); $b ? $z = untyped(1) : null; echo trim($z); }
function joined56(bool $b, array $rows, Holder $o): void { $z = untyped(1); $b ?: $z = declared(); echo trim($z); }
function joined57(bool $b, array $rows, Holder $o): void { if ($b) { $z = untyped(1); } else { $z = declared(); } $z = [$z, 1]; $z = $z[0]; echo trim($z); }
function joined58(bool $b, array $rows, Holder $o): void { if ($b) { $z = $rows[0]; } else { $z = $o->value; } echo trim($z); }
function joined59(bool $b, array $rows, Holder $o): void { if ($b) { $z = $o->value; } else { $z = $rows[0]; } echo trim($z); }
function joined60(bool $b, array $rows, Holder $o): void { if ($b) { $z = $rows[0]; } else { $z = $o->value ?: $o->value ?: ''; } echo trim($z); }
function joined61(bool $b, array $rows, Holder $o): void { if ($b) { $z = $o->value ?: ''; } else { $z = $rows[0]; } echo trim($z); }
function joined62(bool $b, array $rows, Holder $o): void { if ($b) { $z = $rows[0]; } else { $z = $b ? $o->value : 1; } echo trim($z); }
function joined63(bool $b, array $rows, Holder $o): void { if ($b) { $z = $rows[0] ?: 1; } else { $z = $o->value; } echo trim($z); }
function joined64(bool $b, array $rows, Holder $o): void { if ($b) { $z = 1; } else { $z = $o->value; } echo trim($z); }
function joined65(bool $b, array $rows, Holder $o): void { if ($b) { $z = $o->value; } else { $z = 1; } echo trim($z); }
