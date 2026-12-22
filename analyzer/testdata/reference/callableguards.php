<?php
namespace Callableguards;
use function PHPStan\dumpType;
class C {
  /** @param array{handler?: callable(int): int, a?: int|null, ...} $config */
  function call(array $config, bool $m): void {
    unset($config['zz']);
    if (!isset($config['handler'])) { if ($m) { $config['handler'] = 'strlen'; } }
    elseif (!\is_callable($config['handler'])) { throw new \Exception('x'); }
  }
  /** @param array{handler?: callable(int): int, a?: int|null, ...} $config */
  function call2(array $config): void { if (isset($config['handler'])) { if (!is_callable($config['handler'])) { throw new \Exception('x'); } } }
  /** @param array{handler?: callable(int): int, a?: int|null, ...} $config */
  function call3(array $config): void { if (isset($config['handler'])) { if (is_callable($config['handler'])) { throw new \Exception('x'); } } }
  /** @param callable(int): int $h */
  function call4($h): void { if (!is_callable($h)) { throw new \Exception('x'); }  }
  function call5(int $h): void { if (!is_int($h)) { throw new \Exception('x'); }  }
  function call6(int $h): void { if (is_int($h)) { throw new \Exception('x'); }  }
  /** @param array{handler: int} $h */
  function call7(array $h): void { if (!is_int($h['handler'])) { throw new \Exception('x'); }  }
}
