<?php
namespace Agreed\Propertyoffsets;
/** @phpstan-type PR array{a: int, b: int, workers: list<int>}
 * @phpstan-type SR array{self: int, st: list<SR>}
 * @phpstan-type Q PR|null */
class R {
  /** @var ?PR */
  static ?array $pool = null;
  /** @var PR */
  static array $pool2 = ['a' => 1, 'b' => 2, 'workers' => []];
  /** @var ?PR */
  public ?array $ip = null;
  /** @var SR */
  static array $s;
  /** @param PR $p
   * @param SR $s */
  static function x(int $v, string $step, array $p, array $s): void {
    \Agreed\shown(self::$pool);
    \Agreed\shown($p);
    \Agreed\shown($s);
    \Agreed\shown($s['st']);
    \Agreed\shown($s['st'][0]['st']);
    self::$pool2['a'] = 7;
    \Agreed\shown(self::$pool2);
    self::$pool['a'] = 7;
    \Agreed\shown(self::$pool);
    $s['self'] = 8; 
    \Agreed\shown($s);
    self::$s['self'] = 8; 
    \Agreed\shown(self::$s);
  }
  function y(string $k): void { $this->ip['a'] = 7; \Agreed\shown($this->ip);  }
  function z(string $k): void { if ($this->ip === null) return; $this->ip['a'] = 7; \Agreed\shown($this->ip); 
     $this->ip['b'] += 7; \Agreed\shown($this->ip); 
     $this->ip[$k] = 7; \Agreed\shown($this->ip); 
}
}
