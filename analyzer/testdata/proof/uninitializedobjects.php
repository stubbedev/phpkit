<?php
namespace UninitializedObjects;
/** @throws \Exception */
function recovered(string $text): \SimpleXMLElement { return new \SimpleXMLElement($text, LIBXML_RECOVER); }
/** @throws \Exception */
function chosen(string $text, int $options): \SimpleXMLElement { return new \SimpleXMLElement($text, $options); }
function loaded(string $text): \SimpleXMLElement|false { return simplexml_load_string($text, null, LIBXML_RECOVER | LIBXML_NOERROR); }
/** @throws \Exception */
function strict(string $text): \SimpleXMLElement { return new \SimpleXMLElement($text, LIBXML_NOERROR); }
function loadedWell(string $text): \SimpleXMLElement|false { return simplexml_load_string($text); }
function found(\ResourceBundle $bundle, string $key): mixed { return $bundle->get($key); }
function foundFirst(\ResourceBundle $bundle): mixed { return $bundle->get(0) ?? $bundle->get('Version'); }
