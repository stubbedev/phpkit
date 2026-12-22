<?php
namespace Pa;
function s(): string { return 'a'; }
function a(array $c): void { if (isset($c['h'])) { if (is_callable($c['h'])) { echo 1; } } }
function b(array $c): void { if (isset($c['h'])) { if (is_callable($c['h'])) { echo 1; } else { echo 2; } } }
function c(array $c): void { if (isset($c['h'])) { if (!is_callable($c['h'])) { echo 1; } } }
function d(array $c): void { if (isset($c['h'])) { if (is_int($c['h'])) { echo 1; } } }
function e(): void { if (is_string($l = s())) { echo 1; } echo 1; }
function f(): void { while (is_string($l = s())) { echo 1; } }
function g(): void { do { echo 1; } while (is_string($l = s())); }
