<?php
namespace Loopedge;
/** @param list<int> $l */
function c1(array $l): void { foreach ($l as $k) { echo 1; }
  if ($l) { echo $k; } }
/** @param list<int> $l */
function c2(array $l): void { foreach ($l as $k) { echo 1; }
  if ($l !== []) { echo $k; } }
/** @param list<int> $l */
function c3(array $l): void { foreach ($l as $k) { echo 1; }
  if (count($l) > 0) { echo $k; } }
/** @param list<int> $l */
function c4(array $l): void { foreach ($l as $k) { echo 1; }
  if (!$l) { return; }
  echo $k; }
/** @param list<int> $l */
function c5(array $l): void { foreach ($l as $k) { echo 1; }
  if ($l) { echo $k; }
  if (!$l) { return; }
  echo $k; }
function c6(array $l): void { foreach ($l as $k) { echo 1; }
  if (!$l) { return; }
  echo $k; }
function c7(iterable $l): void { foreach ($l as $k) { echo 1; }
  if (!$l) { return; }
  echo $k; }
/** @param list<int> $l */
function c8(array $l): void { foreach ($l as $k) { echo 1; }
  if (isset($l[0])) { echo $k; } 
  if (empty($l)) { return; }
  echo $k; }
