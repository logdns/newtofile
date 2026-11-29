import AppKit

public struct OfficeAvailability {
    public let word: Bool
    public let excel: Bool
    public let powerpoint: Bool
    public let wps: Bool
    public let libreOffice: Bool

    public init() {
        self.init(applicationDirectories: FileManager.default.urls(
            for: .applicationDirectory, in: [.localDomainMask, .userDomainMask]
        )) { NSWorkspace.shared.urlForApplication(withBundleIdentifier: $0) != nil }
    }

    init(applicationDirectories: [URL], isRegistered: (String) -> Bool) {
        func installed(_ identifiers: [String], bundleNames: [String]) -> Bool {
            identifiers.contains(where: isRegistered) || applicationDirectories.contains { directory in
                bundleNames.contains { name in
                    let url = directory.appendingPathComponent(name, isDirectory: true)
                    guard let identifier = Bundle(url: url)?.bundleIdentifier else { return false }
                    return identifiers.contains(identifier)
                }
            }
        }
        word = installed(["com.microsoft.Word"], bundleNames: ["Microsoft Word.app"])
        excel = installed(["com.microsoft.Excel"], bundleNames: ["Microsoft Excel.app"])
        powerpoint = installed(["com.microsoft.Powerpoint"], bundleNames: ["Microsoft PowerPoint.app"])
        wps = installed(["com.kingsoft.wpsoffice.mac", "com.kingsoft.wpsoffice.mac.global", "com.kingsoft.wpsoffice.mac.cn"],
                        bundleNames: ["wpsoffice.app", "WPS Office.app"])
        libreOffice = installed(["org.libreoffice.script"], bundleNames: ["LibreOffice.app"])
    }

    public var availableKinds: [FileKind] {
        FileKind.allCases.filter { kind in
            switch kind {
            case .docx: return word || wps || libreOffice
            case .xlsx: return excel || wps || libreOffice
            case .pptx: return powerpoint || wps || libreOffice
            case .odt, .ods, .odp: return libreOffice
            default: return true
            }
        }
    }

    public var description: String {
        var names: [String] = []
        if word { names.append("Word") }
        if excel { names.append("Excel") }
        if powerpoint { names.append("PowerPoint") }
        if wps { names.append("WPS") }
        if libreOffice { names.append("LibreOffice") }
        return names.isEmpty ? "未检测到办公应用" : "已检测到 " + names.joined(separator: "、")
    }
}
