<?php
namespace Optionarrays;
use function PHPStan\dumpType;
class E { public ?float $attempt = null; /** @var array<string, mixed> */ public array $options = []; /** @var \CurlHandle */ public $handle; public int $errno = 0; public ?\Exception $ex = null; }
class C {
  /** @param array{handler?: callable(int): int, ts?: string|null, a?: int|null, b?: bool, ...} $config */
  function ctor(array $config = []): void {
    $ho = [];
    foreach (['x', 'y', 'a'] as $h) {
      if (\array_key_exists($h, $config)) {
        dumpType($config[$h]);
        if ($config[$h] !== null) { $ho[$h] = $config[$h]; }
        dumpType($config);
        unset($config[$h]);
        dumpType($config);
      }
    }
    dumpType($config); dumpType($ho);
    $ts = \array_key_exists('ts', $config) ? $config['ts'] : null;
    unset($config['ts']);
    dumpType($config);
    if (!isset($config['handler'])) { dumpType($config); }
    elseif (!\is_callable($config['handler'])) { throw new \Exception('x'); }
    elseif (isset($ho['a'])) { throw new \Exception('a'); }
  }
  /** @param array{handler?: callable(int): int, a?: int|null, ...} $config */
  function call(array $config): void {
    if (isset($config['handler'])) { dumpType($config['handler']); if (!is_callable($config['handler'])) { throw new \Exception('x'); } }
  }
  /** @param array{a?: int|null, s?: bool, u?: array{x?: int}|bool, ...} $options */
  function send(array $options): void { $options['s'] = true; dumpType($options); $this->send($options); }
  /** @param array{a?: int|null, u?: array{x?: int}|bool, ...} $options */
  function send2(array $options): void { $options['s'] = true; dumpType($options); $this->send($options); $this->send3($options); }
  /** @param array{a?: int|null, u?: array{x?: int}|bool} $options */
  function send3(array $options): void { $options['s'] = true; dumpType($options); $this->send2($options); }
  /** @return array<string, mixed> */
  function stats(E $e): array {
    $c = \curl_getinfo($e->handle); dumpType($c);
    $c['appconnect_time'] = \curl_getinfo($e->handle, \CURLINFO_APPCONNECT_TIME);
    dumpType($c);
    if ($e->ex) { $c = ['total_time' => $c['total_time'], 'appconnect_time' => $c['appconnect_time']]; }
    dumpType($c); dumpType($c['total_time']);
    $e->attempt = curl_getinfo($e->handle, \CURLINFO_REDIRECT_TIME);
    dumpType(curl_getinfo($e->handle, \CURLINFO_PRIVATE)); dumpType(curl_getinfo($e->handle, \CURLINFO_EFFECTIVE_URL)); dumpType(curl_getinfo($e->handle, \CURLINFO_HTTP_CODE)); dumpType(curl_getinfo($e->handle, \CURLINFO_CONTENT_TYPE)); dumpType(curl_getinfo($e->handle, \CURLINFO_CERTINFO)); dumpType(curl_getinfo($e->handle, \CURLINFO_COOKIELIST)); dumpType(curl_getinfo($e->handle, $e->errno)); dumpType(curl_getinfo($e->handle, null)); dumpType(curl_getinfo($e->handle, 99));
    return $c;
  }
  function opt(): int { return \defined('CURLOPT_INFILESIZE_LARGE') ? (int) \constant('CURLOPT_INFILESIZE_LARGE') : \CURLOPT_INFILESIZE; }
  function opt2(string $n): void { dumpType(\constant('CURLOPT_INFILESIZE_LARGE')); dumpType(constant($n)); dumpType(constant('PHP_EOL')); dumpType(constant('NOPE')); dumpType(constant('Optionarrays\E::X')); }
  /** @param mixed $p
   * @return array{verify?: bool|string} */
  static function normalize($p): array {
    if (!\is_array($p)) { throw new \Exception(''); }
    foreach ($p as $key => $value) {
      if ($key !== 'verify') { throw new \Exception('u'); }
      if (!\is_bool($value) && !\is_string($value)) { throw new \Exception('v'); }
      dumpType($p);
    }
    dumpType($p);
    return $p;
  }
  /** @param array{deferred: \ArrayObject<int, int>, easy: E, attached?: bool, n?: int} $entry */
  function multi(array $entry): void {
    $easy = $entry['easy']; $id = (int) $easy->handle; dumpType($id); $entry['attached'] = false;
    $d = $this->handles[$id] ?? null; dumpType($d);
    if ($d !== null) { unset($this->handles[$id]); if ($d['easy']->ex) { echo $d['easy']->errno; } }
    $this->handles[$id] = $entry;
    dumpType($this->handles[$id]);
    dumpType($easy);
    if (!empty($easy->options['delay'])) { dumpType($easy->options['delay']); }
  }
  /** @var array<int, array{deferred: \ArrayObject<int, int>, easy: E, attached: bool, n?: int}> */ private array $handles = [];
}
/** @return string[] */
function res(string $host): array {
  $a = [];
  if (\function_exists('socket_addrinfo_lookup')) {
    foreach (\socket_addrinfo_lookup($host, '0', ['ai_family' => \AF_INET6]) ?: [] as $info) { dumpType($info); dumpType(\socket_addrinfo_explain($info)); $a[] = '['.\socket_addrinfo_explain($info)['ai_addr']['sin6_addr'].']'; }
  } else {
    $records = dns_get_record($host, DNS_AAAA); dumpType($records);
    foreach ($records ?: [] as $record) { dumpType($record); if (isset($record['ipv6'])) { $a[] = '['.$record['ipv6'].']'; } }
  }
  dumpType($a);
  if ($a === []) { throw new \Exception(''); }
  return $a;
}
/** @param array{hf?: \Exception|null, mih?: mixed, ts?: mixed} $o */
function curl(array $o): void {}
/** @return array{ts?: string} */
function make(): array { return []; }
/** @return array<string, mixed> */
function make2(): array { return []; }
/** @param array<string, mixed> $h */
function utils(array $h): void {
  $c = make2(); if (isset($h['mih'])) { $c['mih'] = $h['mih']; } dumpType($c); curl($c);
  $c = make(); if (isset($h['mih'])) { $c['mih'] = $h['mih']; } dumpType($c); curl($c);
}
