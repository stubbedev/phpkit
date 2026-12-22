<?php
namespace Explicitlists;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class DD implements \ArrayAccess { public function offsetExists($o): bool { return true; } public function offsetGet(mixed $k): mixed { return 1; } public function offsetSet($k, $v): void {} public function offsetUnset($k): void {} }
class K { /** @var array|DD */ protected $data = [];
  public function b(): void { $this->data = [1]; }
  public function a(): void {
    show($this->data['x']); show(array_keys($this->data['x']));
  }
  public static function wrap(mixed $v): array { return [$v]; }
  /** @return array */ public static function wrap2($v) { return [$v]; }
  /** @param mixed $d
   * @param array<mixed> $am */
  public function u($d, mixed $value, array $am): void {
    $values = self::wrap($value); show($values); $v2 = self::wrap2($value);
    $e = is_array($d) && array_is_list($d) ? $d : [];
    if (is_array($d) && array_is_list($d)) { show($d); show([...$d, ...$values]);
      array_unique([...$d, ...$values]);
      array_unique([...$d, ...$v2]);
      array_unique([...$d, ...$d]);
      array_unique($d);
      array_unique([...$d, ...$am]);
      array_unique([...$d]);
      array_unique([$value]);
      array_unique($d + $am);
      array_unique($am);
      array_unique($values);
    }
    if (is_array($d)) { array_unique($d); array_unique([...$d]); array_unique([...$values, ...$d]); }
  }
}
