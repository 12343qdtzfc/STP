# STP 分类体系说明（13 大战线 + 内置即用 + 商业参考）

> 作者: kongbai ｜ 版本: 1.0

STP 将收集到的 **286 个已下载开源防御仓库**（另附 85 条补充索引链接）按防御功能划分为 A~M 共 13 大战线，并将预编译可执行工具单列为 `READY` 分组、商业闭源方案单列为 `COMM` 参考。

## 总览

| 代码 | 分类名称 | 仓库数 | 定位 |
|---|---|---:|---|
| `A` | 综合规范、OWASP MASVS 标准与 Awesome 资源索引 | 9 | 安全开发规范基线与防御情报索引 |
| `B` | Native / C / C++ 与 LLVM 编译期混淆保护 | 35 | OLLVM 控制流平坦化、字符串加密、指令替换等 |
| `C` | .NET 程序集混淆保护 | 32 | ConfuserEx 系重命名、控制流混淆、常量加密、反调试保护 |
| `D` | Android 与 Java 应用加固 | 29 | DEX 加壳、抽取壳、Java/Kotlin 字节码混淆与加固框架 |
| `E` | JavaScript / Python 等脚本语言混淆 | 38 | JS 混淆、AST 变形、Python 字节码加密与反调试保护 |
| `F` | 加壳、压缩壳与代码虚拟化保护 (VM) | 23 | UPX 压缩壳、代码虚拟化虚拟机保护（论文证实对 AI 逆向抑制最强） |
| `G` | 反调试、反分析与反虚拟机环境检测 | 35 | 检测调试器、Patch 断点、隐藏调试痕迹、反沙箱检测 |
| `H` | 反 Hook、反 Frida、反注入与 RASP 运行时自防护 | 46 | 检测 Frida/LSPosed/Xposed、Inline Hook 校验、运行时完整性自保护 |
| `I` | Root、模拟器与越狱环境检测 | 13 | 识别 Root 权限、Magisk/SU 痕迹、模拟器特征与越狱环境 |
| `J` | 反篡改与文件完整性校验 | 2 | 签名校验、文件哈希校验、防二次打包与防补丁 |
| `K` | 白盒密码、软件多样性与水印 | 13 | 白盒 AES/SM4 密钥隐藏、软件多样化编译、版权追踪水印 |
| `L` | 对抗 AI 自动逆向与相关评测基准 | 3 | 针对 LLM 辅助逆向的混淆、抗反编译提示与防护评测基准 |
| `M` | 自测对抗工具（用来攻击自己的防护） | 8 | Frida、objection、JADX、Apktool 等，用来检验自家防护强度，非防御本体 |

> 注：J 类（反篡改与完整性）独立仓库数量较少，是因为大量完整性自检代码直接集成在 H 类（RASP / 运行时保护）项目中。

## 各战线代表开源项目（按 Stars 排序，全部已收录索引）

### A · 综合规范、OWASP MASVS 标准与 Awesome 资源索引

- **ashishb/android-security-awesome**（9935 Stars，`Android`）：A collection of android security related resources - ashishb/android-security-awesome  
  仓库地址：`https://github.com/ashishb/android-security-awesome`
- **OWASP/owasp-masvs**（2503 Stars，`跨平台/通用`）：The OWASP MASVS (Mobile Application Security Verification Standard) is the industry standard for mobile app se  
  仓库地址：`https://github.com/OWASP/owasp-masvs`
- **weizman/awesome-javascript-anti-debugging**（139 Stars，`JS/Web`）：javascript based browser anti debugging techniques resources  
  仓库地址：`https://github.com/weizman/awesome-javascript-anti-debugging`
- **killvxk/awesome-obfuscations**（87 Stars，`跨平台/通用`）：https://github.com/d35ha/xObf  
  仓库地址：`https://github.com/killvxk/awesome-obfuscations`
- **lich4/awesome-ollvm**（70 Stars，`跨平台/通用`）：List of (truly) awesome Obfuscator-LLVMs and IDA deobfuscation plugins  
  仓库地址：`https://github.com/lich4/awesome-ollvm`
- **STMCyber/Awesome-Excel4.0**（38 Stars，`跨平台/通用`）：List of Awesome Excel4.0/XLM tricks and functions useful for Red Team and Blue Team. This list is for anyone w  
  仓库地址：`https://github.com/STMCyber/Awesome-Excel4.0`
- **Shell-Company/poltergeist**（20 Stars，`跨平台/通用`）：A tool to encode and decode content as whitespace  
  仓库地址：`https://github.com/Shell-Company/poltergeist`
- **theblackcat102/awesome-code-obfuscation**（17 Stars，`跨平台/通用`）：Collections of code obfuscation libaries for different languages ( in progress )  
  仓库地址：`https://github.com/theblackcat102/awesome-code-obfuscation`

### B · Native / C / C++ 与 LLVM 编译期混淆保护

- **obfuscator-llvm/obfuscator**（4400 Stars，`Windows`）：Contribute to obfuscator-llvm/obfuscator development by creating an account on GitHub.  
  仓库地址：`https://github.com/obfuscator-llvm/obfuscator`
- **HikariObfuscator/Hikari**（2104 Stars，`Windows`）：LLVM Obfuscator  
  仓库地址：`https://github.com/HikariObfuscator/Hikari`
- **open-obfuscator/o-mvll**（1214 Stars，`Android`）：:electron: O-MVLL is a code obfuscation tool based on LLVM for native code (Android and iOS).  
  仓库地址：`https://github.com/open-obfuscator/o-mvll`
- **gmh5225/awesome-llvm-security**（903 Stars，`Windows`）：awesome llvm security [Welcome to PR]  
  仓库地址：`https://github.com/gmh5225/awesome-llvm-security`
- **Gality369/CS-Loader**（833 Stars，`Windows`）：CSLoader is a general purpose obfuscation and anti-virus tool based on a reimplementation of the llvm project   
  仓库地址：`https://github.com/Gality369/CS-Loader`
- **amimo/goron**（721 Stars，`Windows`）：Yet another llvm based obfuscator  
  仓库地址：`https://github.com/amimo/goron`
- **DreamSoule/ollvm17**（675 Stars，`Windows`）：Obfuscation LLVM 17  
  仓库地址：`https://github.com/DreamSoule/ollvm17`
- **obpo-project/obpo-plugin**（628 Stars，`Windows`）：An OLLVM-CFF Deobfuscation Plugin  
  仓库地址：`https://github.com/obpo-project/obpo-plugin`

### C · .NET 程序集混淆保护

- **yck1509/ConfuserEx**（3754 Stars，`.NET`）：An open-source, free protector for .NET applications  
  仓库地址：`https://github.com/yck1509/ConfuserEx`
- **obfuscar/obfuscar**（3251 Stars，`.NET`）：Open source obfuscation tool for .NET assemblies  
  仓库地址：`https://github.com/obfuscar/obfuscar`
- **mkaring/ConfuserEx**（2919 Stars，`.NET`）：An open-source, free protector for .NET applications - mkaring/ConfuserEx  
  仓库地址：`https://github.com/mkaring/ConfuserEx`
- **NotPrab/.NET-Obfuscator**（1505 Stars，`.NET`）：Lists of .NET Obfuscator (Free, Freemium, Paid and Open Source )  
  仓库地址：`https://github.com/NotPrab/.NET-Obfuscator`
- **focus-creative-games/obfuz**（866 Stars，`.NET`）：Obfuz：功能强大的开源 Unity 代码混淆插件。深度集成 Unity 工作流，配置简单，支持 HybridCLR、xLua 等热更新方案。A powerful open-source code obfuscatio  
  仓库地址：`https://github.com/focus-creative-games/obfuz`
- **vxlang/vxlang-page**（807 Stars，`.NET`）：protector & obfuscator & code virtualizer  
  仓库地址：`https://github.com/vxlang/vxlang-page`
- **bitmono-project/BitMono**（591 Stars，`.NET`）：Obfuscator for .NET and Mono, with a customizable engine for building your own obfuscators.  
  仓库地址：`https://github.com/bitmono-project/BitMono`
- **ViRb3/de4dot-cex**（571 Stars，`.NET`）：📦 de4dot deobfuscator with full support for vanilla ConfuserEx  
  仓库地址：`https://github.com/ViRb3/de4dot-cex`

### D · Android 与 Java 应用加固

- **facebook/redex**（6326 Stars，`Android`）：A bytecode optimizer for Android apps. Contribute to meta/redex development by creating an account on GitHub.  
  仓库地址：`https://github.com/facebook/redex`
- **guardsquare/proguard**（3706 Stars，`Android`）：ProGuard, Java optimizer and obfuscator. Contribute to Guardsquare/proguard development by creating an account  
  仓库地址：`https://github.com/guardsquare/proguard`
- **rednaga/APKiD**（2662 Stars，`Android`）：Android Application Identifier for Packers, Protectors, Obfuscators and Oddities - PEiD for Android  
  仓库地址：`https://github.com/rednaga/APKiD`
- **ClaudiuGeorgiu/Obfuscapk**（1272 Stars，`Android`）：An automatic obfuscation tool for Android apps that works in a black-box fashion, supports advanced obfuscatio  
  仓库地址：`https://github.com/ClaudiuGeorgiu/Obfuscapk`
- **luoyesiqiu/dpt-shell**（1212 Stars，`Android`）：An android Dex protection shell implementation. Contribute to luoyesiqiu/dpt-shell development by creating an    
  仓库地址：`https://github.com/luoyesiqiu/dpt-shell`
- **CodingGay/BlackObfuscator**（1136 Stars，`Android`）：Black Obfuscator is an obfuscator for Android APK DexFile, it can help developer to protect source code by con  
  仓库地址：`https://github.com/CodingGay/BlackObfuscator`
- **xopJack/XopProtector**（346 Stars，`Android`）：Android APK 加固工具（DEX 加密 + 壳保护 + 反调试），Android加固平台，Android APK protector (packer + native shell)  
  仓库地址：`https://github.com/xopJack/XopProtector`
- **pgarba/kraftwerk**（309 Stars，`Android`）：An MLIR-based lifter and deobfuscator for obfuscated code. x86-64 · i386 · AArch64 · ARMv7 · RISC-V · eBPF · .  
  仓库地址：`https://github.com/pgarba/kraftwerk`

### E · JavaScript / Python 等脚本语言混淆

- **javascript-obfuscator/javascript-obfuscator**（16394 Stars，`JS/Web`）：A powerful obfuscator for JavaScript and Node.js  
  仓库地址：`https://github.com/javascript-obfuscator/javascript-obfuscator`
- **dashingsoft/pyarmor**（5237 Stars，`Python`）：A tool used to obfuscate python scripts, bind obfuscated scripts to fixed machine or expire obfuscated scripts  
  仓库地址：`https://github.com/dashingsoft/pyarmor`
- **j4k0xb/webcrack**（3118 Stars，`JS/Web`）：Deobfuscate obfuscator.io, unminify and unpack bundled javascript  
  仓库地址：`https://github.com/j4k0xb/webcrack`
- **bytenode/bytenode**（2986 Stars，`JS/Web`）：A minimalist bytecode compiler for Node.js. Contribute to bytenode/bytenode development by creating an account  
  仓库地址：`https://github.com/bytenode/bytenode`
- **0xsdeo/AntiDebug_Breaker**（2298 Stars，`JS/Web`）：JavaScript Reverse Tools -- JS逆向工具  
  仓库地址：`https://github.com/0xsdeo/AntiDebug_Breaker`
- **camwiegert/baffle**（1747 Stars，`JS/Web`）：A tiny javascript library for obfuscating and revealing text in DOM elements. :astonished:  
  仓库地址：`https://github.com/camwiegert/baffle`
- **relative/synchrony**（1273 Stars，`JS/Web`）：javascript-obfuscator cleaner & deobfuscator  
  仓库地址：`https://github.com/relative/synchrony`
- **kuizuo/js-deobfuscator**（1199 Stars，`JS/Web`）：An automated JavaScript deobfuscation tool based on Babel AST, with an online playground, CLI, and programmabl  
  仓库地址：`https://github.com/kuizuo/js-deobfuscator`

### F · 加壳、压缩壳与代码虚拟化保护 (VM)

- **upx/upx**（18095 Stars，`Windows`）：UPX - the Ultimate Packer for eXecutables. Contribute to upx/upx development by creating an account on GitHub.  
  仓库地址：`https://github.com/upx/upx`
- **ergrelet/themida-unmutate**（418 Stars，`Windows`）：Static deobfuscator for Themida, WinLicense and Code Virtualizer 3.x's mutation-based obfuscation.  
  仓库地址：`https://github.com/ergrelet/themida-unmutate`
- **keowu/Ryujin**（356 Stars，`Windows`）：Ryūjin Protector - Is a Intel Arch - BIN2BIN - PE Obfuscation/Protection/DRM tool  
  仓库地址：`https://github.com/keowu/Ryujin`
- **dmaivel/covirt**（293 Stars，`Windows`）：An x86-64 code virtualizer for VM based obfuscation  
  仓库地址：`https://github.com/dmaivel/covirt`
- **meowette/guardian-rs**（216 Stars，`Windows`）：x86-64 code/pe virtualizer  
  仓库地址：`https://github.com/meowette/guardian-rs`
- **DosX-dev/UPX-Patcher**（198 Stars，`Windows`）：Make "upx -d" unpacking impossible!  
  仓库地址：`https://github.com/DosX-dev/UPX-Patcher`
- **SilentVoid13/Silent_Packer**（122 Stars，`Windows`）：An ELF / PE binary packer written in pure C, made for fun  
  仓库地址：`https://github.com/SilentVoid13/Silent_Packer`
- **onurkun/RustAegis**（106 Stars，`Windows`）：Advanced Rust code virtualization and obfuscation framework  
  仓库地址：`https://github.com/onurkun/RustAegis`

### G · 反调试、反分析与反虚拟机环境检测

- **ayoubfaouzi/al-khaser**（7213 Stars，`Windows`）：Public malware techniques used in the wild: Virtual Machine, Emulation, Debuggers, Sandbox detection.  - ayoub  
  仓库地址：`https://github.com/ayoubfaouzi/al-khaser`
- **x64dbg/ScyllaHide**（4433 Stars，`Windows`）：Advanced usermode anti-anti-debugger. Forked from https://bitbucket.org/NtQuery/scyllahide  
  仓库地址：`https://github.com/x64dbg/ScyllaHide`
- **Air14/HyperHide**（1694 Stars，`Windows`）：Hypervisor based anti anti debug plugin for x64dbg  
  仓库地址：`https://github.com/Air14/HyperHide`
- **KiExitDispatcher/GoDefender**（853 Stars，`Windows`）：Anti Virtulization, Anti Debugging, AntiVM, Anti Virtual Machine, Anti Debug, Anti Sandboxie, Anti Sandbox, VM  
  仓库地址：`https://github.com/KiExitDispatcher/GoDefender`
- **chokepoint/azazel**（815 Stars，`Windows`）：Azazel is a userland rootkit based off of the original LD_PRELOAD technique from Jynx rootkit.  It is more rob  
  仓库地址：`https://github.com/chokepoint/azazel`
- **HackOvert/AntiDBG**（812 Stars，`Windows`）：A bunch of Windows anti-debugging tricks for x86 and x64.  
  仓库地址：`https://github.com/HackOvert/AntiDBG`
- **secrary/makin**（741 Stars，`Windows`）：makin - reveal anti-debugging and anti-VM tricks [This project is not maintained anymore]  
  仓库地址：`https://github.com/secrary/makin`
- **strivexjun/XAntiDebug**（701 Stars，`Windows`）：VMProtect 3.x Anti-debug Method Improved  
  仓库地址：`https://github.com/strivexjun/XAntiDebug`

### H · 反 Hook、反 Frida、反注入与 RASP 运行时自防护

- **baidu/openrasp**（2993 Stars，`跨平台/通用`）：🔥Open source RASP solution. Contribute to baidu/openrasp development by creating an account on GitHub.  
  仓库地址：`https://github.com/baidu/openrasp`
- **lico-n/ZygiskFrida**（1108 Stars，`跨平台/通用`）：Injects frida gadget using zygisk to bypass anti-tamper checks.  
  仓库地址：`https://github.com/lico-n/ZygiskFrida`
- **suifei/fridare**（1020 Stars，`Android`）：强大的 Frida 重打包工具，用于 iOS 和 Android。轻松修改 Frida 特征，增强隐蔽性，绕过检测。简化逆向工程和安全测试。Powerful Frida repackaging tool for iOS    
  仓库地址：`https://github.com/suifei/fridare`
- **apkunpacker/AntiFrida_Bypass**（560 Stars，`Android`）：Generic Script To Bypass Some AntiFrida Checks  
  仓库地址：`https://github.com/apkunpacker/AntiFrida_Bypass`
- **talsec/Free-RASP-Community**（528 Stars，`Android`）：SDK providing threat detection & security monitoring for mobile devices. Works with Flutter, React Native, And  
  仓库地址：`https://github.com/talsec/Free-RASP-Community`
- **muellerberndt/frida-detection**（496 Stars，`Android`）：A couple of methods for detecting Frida on Android.  
  仓库地址：`https://github.com/muellerberndt/frida-detection`
- **talsec/Free-RASP-Android**（292 Stars，`Android`）：SDK providing threat detection and security monitoring for Android devices. Shield your app with free RASP for  
  仓库地址：`https://github.com/talsec/Free-RASP-Android`
- **talsec/Free-RASP-Flutter**（262 Stars，`Android`）：Flutter library for Android and iOS mobile devices. SDK providing threat detection and security monitoring. Sh  
  仓库地址：`https://github.com/talsec/Free-RASP-Flutter`

### I · Root、模拟器与越狱环境检测

- **scottyab/rootbeer**（2989 Stars，`Android`）：Simple to use root checking Android library and sample app - scottyab/rootbeer  
  仓库地址：`https://github.com/scottyab/rootbeer`
- **chrisneagu/FTC-Skystone-Dark-Angels-Romania-2020**（334 Stars，`Android`）：NOTICE This repository contains the public FTC SDK for the SKYSTONE (2019-2020) competition season. If you are  
  仓库地址：`https://github.com/chrisneagu/FTC-Skystone-Dark-Angels-Romania-2020`
- **thii/DTTJailbreakDetection**（308 Stars，`iOS`）：A jailbreak detection library for iOS  
  仓库地址：`https://github.com/thii/DTTJailbreakDetection`
- **MGz-Staze/tools-Termux**（151 Stars，`Android`）：Cara Update dan Upgrade Termux  pkg update && pkg upgrade  Tools Pendukung untuk Termux  Tools pendukung yang    
  仓库地址：`https://github.com/MGz-Staze/tools-Termux`
- **hojjatsajjadinia/AndRoPass**（105 Stars，`Android`）：Tool to check the strength of Android root and emulator detection  
  仓库地址：`https://github.com/hojjatsajjadinia/AndRoPass`
- **CalebFenton/AndroidEmulatorDetect**（46 Stars，`Android`）：Android Emulator Detection  
  仓库地址：`https://github.com/CalebFenton/AndroidEmulatorDetect`
- **NoobDigital/react-native-shieldscan**（24 Stars，`Android`）：Instant device integrity + screen protection for React Native. Detect root/jailbreak, Frida, debugger attachme  
  仓库地址：`https://github.com/NoobDigital/react-native-shieldscan`
- **secfb/Frida-Android-SSL-Pinning-Script**（18 Stars，`Android`）：Frida Android SSL Pinning/RootDetection/Emulator Detection Bypass Script List  
  仓库地址：`https://github.com/secfb/Frida-Android-SSL-Pinning-Script`

### J · 反篡改与文件完整性校验

- **mike1k/HookHunter**（265 Stars，`跨平台/通用`）：Analyze patches in a process. Contribute to mike1k/HookHunter development by creating an account on GitHub.  
  仓库地址：`https://github.com/mike1k/HookHunter`
- **MuCheng2007/software-protection-skill**（14 Stars，`跨平台/通用`）：AI 写好了软件，授权怎么保护？从公开破解案例反推卡密、激活码、离线许可证与联网验证设计。Vendor-neutral Agent Skill for software licensing, license key va  
  仓库地址：`https://github.com/MuCheng2007/software-protection-skill`

### K · 白盒密码、软件多样性与水印

- **SideChannelMarvels/Deadpool**（687 Stars，`跨平台/通用`）：Repository of various public white-box cryptographic implementations and their practical attacks.  
  仓库地址：`https://github.com/SideChannelMarvels/Deadpool`
- **ph4r05/Whitebox-crypto-AES**（382 Stars，`跨平台/通用`）：Whitebox AES implementation in C++. Chow, Karroumi.  
  仓库地址：`https://github.com/ph4r05/Whitebox-crypto-AES`
- **ph4r05/Whitebox-crypto-AES-java**（106 Stars，`跨平台/通用`）：Whitebox AES implementation in Java. Chow scheme.  
  仓库地址：`https://github.com/ph4r05/Whitebox-crypto-AES-java`
- **cryptolu/whitebox**（78 Stars，`跨平台/通用`）：White-box Analysis and Implementation Tools  
  仓库地址：`https://github.com/cryptolu/whitebox`
- **chrku/whitebox_crypto**（30 Stars，`跨平台/通用`）：Whitebox AES implementation in C++  
  仓库地址：`https://github.com/chrku/whitebox_crypto`
- **haael/white-box-fapkc**（29 Stars，`Android`）：White-box cryptography based on FAPKC algorithm  
  仓库地址：`https://github.com/haael/white-box-fapkc`
- **hellman/thesis**（26 Stars，`跨平台/通用`）：Design and Cryptanalysis of Symmetric-Key Algorithms in Black and White-box Models  
  仓库地址：`https://github.com/hellman/thesis`
- **quarkslab/BVWhiteBox**（22 Stars，`跨平台/通用`）：This PoC illustrates our work on asymmetric white-box cryptography, it can be used to generate a set of lookup  
  仓库地址：`https://github.com/quarkslab/BVWhiteBox`

### L · 对抗 AI 自动逆向与相关评测基准

- **qybaihe/bla**（9319 Stars，`Android`）：🛡️ BLA (bla-agents / Blind LLM Agents) — Open-source Blue Defense MCP server & CLI protecting JS/TS, Electron    
  仓库地址：`https://github.com/qybaihe/bla`
- **reverse-craft/smart-fs**（6 Stars，`JS/Web`）：MCP server for AI-assisted JavaScript reverse engineering. Beautifies minified/obfuscated code and truncates l  
  仓库地址：`https://github.com/reverse-craft/smart-fs`
- **DavidBeste/llm-code-deobfuscation**（2 Stars，`跨平台/通用`）：Contribute to DavidBeste/llm-code-deobfuscation development by creating an account on GitHub.  
  仓库地址：`https://github.com/DavidBeste/llm-code-deobfuscation`

### M · 自测对抗工具（用来攻击自己的防护）

- **skylot/jadx**（52478 Stars，`Android`）：Dex to Java decompiler. Contribute to skylot/jadx development by creating an account on GitHub.  
  仓库地址：`https://github.com/skylot/jadx`
- **iBotPeaches/Apktool**（27721 Stars，`Android`）：A tool for reverse engineering Android apk files. Contribute to iBotPeaches/Apktool development by creating an  
  仓库地址：`https://github.com/iBotPeaches/Apktool`
- **frida/frida**（23349 Stars，`跨平台/通用`）：Main repo for hosting release binaries. Contribute to frida/frida development by creating an account on GitHub  
  仓库地址：`https://github.com/frida/frida`
- **sensepost/objection**（9574 Stars，`跨平台/通用`）：📱 objection - runtime mobile exploration. Contribute to sensepost/objection development by creating an account  
  仓库地址：`https://github.com/sensepost/objection`
- **CodingGay/BlackDex**（6508 Stars，`Android`）：BlackDex is an Android unpack(dexdump) tool, it supports Android 5.0~12 and need not rely to any environment.    
  仓库地址：`https://github.com/CodingGay/BlackDex`
- **WooyunDota/DumpDex**（92 Stars，`Android`）：Android Unpack tool based on Cydia  
  仓库地址：`https://github.com/WooyunDota/DumpDex`
- **overkazaf/unpack**（23 Stars，`Android`）：Android unpacker: scan → dump → repair → verify. 24 packer vendors, 3 engines (Memory/Frida/eBPF), DEX repair    
  仓库地址：`https://github.com/overkazaf/unpack`
- **xz2762862767/DEXFORGE**（21 Stars，`Android`）：DEXFORGE · 多引擎 Android 脱壳工作台 / enterprise packer detector, memory DEX dump, Frida scripts  
  仓库地址：`https://github.com/xz2762862767/DEXFORGE`
