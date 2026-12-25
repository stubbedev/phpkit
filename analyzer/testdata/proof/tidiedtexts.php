<?php
namespace TidiedTexts;
/** @param array<string, mixed> $config */
function configured(string $text, array $config): \tidy|false { return tidy_parse_string($text, $config); }
function plain(string $text): \tidy|false { return tidy_parse_string($text); }
function version(\tidy $tidy): int { return $tidy->getHtmlVer(); }
function status(\tidy $tidy): int { return $tidy->getStatus(); }
