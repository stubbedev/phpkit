<?php
namespace Agreed\Arraykeytests;
class L { /** @return array<string, self> */ static function gl() { return []; } }
function a($m, array $v): void {
 \Agreed\shown(array_filter(array_keys(L::gl()), fn ($p): bool => ! str_starts_with($p, 'a')));
 \Agreed\shown(array_filter(array_keys($m), fn ($p): bool => ! str_starts_with($p, 'a')));
 \Agreed\shown(array_filter(array_keys($m)));
 foreach (array_keys($m) as $k) { \Agreed\shown($k); str_starts_with($k, 'a'); }
}
final class IT { const J = 2, P = 3, G = 1; const Formats = [self::J => 'jpeg', self::P => 'png', self::G => 'gif']; const Two = ['a' => 1, 'b' => 1, 'c' => 2];
 /** @param callable-string $f */ static function inv(string $f): void {}
 /** @param IT::J|IT::P $t
  * @param 2|3 $u */ function a(int $t, $u): void { \Agreed\shown($t); \Agreed\shown(self::Formats); \Agreed\shown(self::Formats[$t]); \Agreed\shown(self::Formats[$u]); \Agreed\shown(array_flip(self::Formats)); \Agreed\shown(array_flip(self::Two)); $z = array_flip(self::Formats); \Agreed\shown($z + ['jpg' => 2]); self::inv('imagegif'); self::inv('imagejpeg'); $w = 'imagegif'; self::inv($w); }
}
