<?php
namespace EmptyNames;
/** @throws \RuntimeException */
function opened(string $directory): \Iterator { return new \DirectoryIterator($directory); }
/** @throws \RuntimeException */
function openedHere(): \Iterator { return new \DirectoryIterator('.'); }
/** @throws \DOMException */
function attributed(\DOMElement $element, string $name): void { $element->setAttribute($name, 'a'); }
/** @throws \DOMException */
function identified(\DOMElement $element, string $id): void { $element->setAttribute('id', $id); }
function added(\SimpleXMLElement $element, string $name): void { $element->addChild($name); }
function spaced(\SimpleXMLElement $element, string $space): void { $element->addAttribute('a', 'b', $space); }
function prefixed(\SimpleXMLElement $element, string $space): void { $element->addChild('a'); $element->addAttribute('p:a', 'b', $space); $element->addAttribute('a', 'b'); }
function saved(\SimpleXMLElement $element, string $file): void { $element->asXML($file); }
function printed(\SimpleXMLElement $element): void { $element->asXML(); }
function emitted(string $file): void { yaml_emit_file($file, 1); }
/** @param array<string, string> $callbacks */
function emittedBy(array $callbacks): string { return yaml_emit(1, YAML_ANY_ENCODING, YAML_ANY_BREAK, $callbacks); }
function emittedPlain(): string { return yaml_emit(['a' => 1]); }
function paired(int $kind): void { socket_create_pair(AF_UNIX, $kind, 0, $pair); }
function pairedStreams(): void { socket_create_pair(AF_UNIX, SOCK_STREAM | SOCK_CLOEXEC, 0, $pair); }
