<?php
namespace Agreed\Arraykeys;
function a(?array $u, array $v, $m): void {
 \Agreed\shown(key($m));
 substr(key($u), 1);
 substr(key($v), 1);
 substr(array_key_first($v), 1);
 \Agreed\shown(array_filter(array_keys($m)));
 dirname(array_values(array_filter(array_keys($v), fn ($p): bool => ! str_starts_with($p, 'a')))[0]);
}
/** @param callable-string $f */ function inv(string $f): void {}
/** @param callable $f */ function inw($f): void {}
/** @param 'strlen'|'nope' $x
 * @param 'strlen'|'trim' $y */
function b($x, $y): void { inv($x); inv($y); inv('nope'); inw($x); inw($y); inw('nope'); inv('imagejpeg'); inv('imageavif'); inv('imagecreatefrombmp'); inv('imagewebp'); }
function c(string $p, int $n): void {
}
/** @param list<int> $l
 * @param non-empty-list<int> $n
 * @param array<string,int> $a
 * @param non-empty-array<string,int> $b */
function d(array $l, array $n, array $a, array $b): void {
}
