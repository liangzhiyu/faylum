import AppKit
import ImageIO

// Normalize this artwork's tile to the legacy macOS icon grid. The generated
// source contains stray alpha outside its tile, which must not reach the ICNS.
guard CommandLine.arguments.count == 3,
      let source = CGImageSourceCreateWithURL(URL(fileURLWithPath: CommandLine.arguments[1]) as CFURL, nil),
      let image = CGImageSourceCreateImageAtIndex(source, 0, nil),
      let context = CGContext(data: nil, width: 1024, height: 1024,
                              bitsPerComponent: 8, bytesPerRow: 0,
                              space: CGColorSpaceCreateDeviceRGB(),
                              bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)
else { fatalError("Cannot read icon or create RGBA canvas") }

// Bounds of the mint tile in the 1254px source, excluding the generated fringe.
let scale = CGFloat(image.width) / 1254
let bounds = CGRect(x: 110 * scale, y: 132 * scale,
                    width: 1032 * scale, height: 990 * scale)
guard let tile = image.cropping(to: bounds) else { fatalError("Invalid icon bounds") }
let rect = CGRect(x: 100, y: 100, width: 824, height: 824)
context.addPath(CGPath(roundedRect: rect, cornerWidth: 185, cornerHeight: 185, transform: nil))
context.clip()
context.interpolationQuality = .high
context.draw(tile, in: rect)
guard let output = context.makeImage(),
      let destination = CGImageDestinationCreateWithURL(
        URL(fileURLWithPath: CommandLine.arguments[2]) as CFURL, "public.png" as CFString, 1, nil)
else { fatalError("Cannot write icon") }
CGImageDestinationAddImage(destination, output, nil)
guard CGImageDestinationFinalize(destination) else { fatalError("Cannot save icon") }
