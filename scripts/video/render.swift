// Draws a 1280x720 PNG with a white text centered on black.
// Usage: swift render.swift "<text>" <output.png>
import AppKit

let arguments = CommandLine.arguments
let size = NSSize(width: 1280, height: 720)
let image = NSBitmapImageRep(
    bitmapDataPlanes: nil, pixelsWide: 1280, pixelsHigh: 720, bitsPerSample: 8,
    samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
    colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!

NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: image)
NSColor.black.setFill()
NSRect(origin: .zero, size: size).fill()

let text = NSAttributedString(
    string: arguments[1],
    attributes: [.font: NSFont.boldSystemFont(ofSize: 72), .foregroundColor: NSColor.white])
let box = text.size()
text.draw(at: NSPoint(x: (size.width - box.width) / 2, y: (size.height - box.height) / 2))

try! image.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: arguments[2]))
