<?php
namespace Castoperands;
use function PHPStan\dumpType;
class C {
  function y(string $h, array $m, object $o): void {
    $q = $m['a']['b']; dumpType($q); dumpType('[' . $q); dumpType('[' . $m['a']['b'] . ']'); dumpType('[' . $o . ']'); $z = '[' . $m . ']'; dumpType($z);
    foreach (\socket_addrinfo_lookup($h, '0', []) ?: [] as $info) { dumpType($info); $e = \socket_addrinfo_explain($info); dumpType($e); dumpType($e['ai_addr']); dumpType('[' . $e['ai_addr']); dumpType('[' . $e['ai_addr']['f'] . ']'); }
  }
  /** @param array<string>|false $a */
  function z($a, string $u, string $t, bool $b): void {
    $l = curl_getinfo($o0 = curl_init()); echo $l["url"]; $l['z'] = 1; dumpType($l); $a['z'] = 'b'; dumpType($a);
    if ($b) { $n = null; } else { $n = false; } $n['x'] = 1; dumpType($n); $f = false; $f['x'] = 1; dumpType($f);
    dumpType($t . $u); dumpType($t . 'a'); dumpType('0' . $t);
  }
}
