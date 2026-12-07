#!/usr/bin/env python3
"""生成 Gately 的 apt 仓库索引（不含签名，签名由 publish.sh 用 gpg 完成）。

用法：python3 -I deploy/apt/mkrepo.py <仓库目录> [--add <deb>...] [--keep N]

仓库布局（单一发行版 stable、单一组件 main）：
  pool/main/g/gately/gately_<版本>_<架构>.deb
  dists/stable/main/binary-<架构>/Packages、Packages.gz
  dists/stable/Release

--add   把 deb 复制进 pool（按包内的版本与架构重命名为 Debian 惯用文件名）
--keep  每个架构只保留最新的 N 个版本，较旧的 deb 从 pool 中删除（默认 3）

只依赖 Python 标准库，macOS 与 Linux 都能运行。
"""

import argparse
import email.utils
import gzip
import hashlib
import io
import os
import shutil
import sys
import tarfile

SUITE = "stable"
COMPONENT = "main"
# 发布的全部架构；没有对应安装包的架构也生成空的 Packages，apt 在这些架构上报「找不到软件包」而不是 404
ARCHES = ["amd64", "arm64", "armhf", "riscv64"]
POOL = os.path.join("pool", COMPONENT, "g", "gately")


def read_ar(path):
    """读取 ar 归档（deb 的外层格式），返回 {成员名: 内容}。"""
    members = {}
    with open(path, "rb") as f:
        if f.read(8) != b"!<arch>\n":
            raise ValueError(f"{path} 不是 deb 文件")
        while True:
            header = f.read(60)
            if len(header) < 60:
                break
            name = header[:16].decode().strip().rstrip("/")
            size = int(header[48:58].decode().strip())
            members[name] = f.read(size)
            # 成员按 2 字节对齐
            if size % 2 == 1:
                f.read(1)
    return members


def deb_control(path):
    """取出 deb 的 control 文件内容。"""
    members = read_ar(path)
    for name, data in members.items():
        if name.startswith("control.tar"):
            # tarfile 自动识别 gz / xz 压缩
            with tarfile.open(fileobj=io.BytesIO(data)) as tar:
                for m in tar.getmembers():
                    if m.name in ("./control", "control"):
                        return tar.extractfile(m).read().decode()
    raise ValueError(f"{path} 中没有 control 文件")


def parse_control(text):
    """解析 control 字段，保留原有顺序与多行字段（续行以空格开头）。"""
    fields = []
    for line in text.rstrip("\n").split("\n"):
        if line.startswith((" ", "\t")) and fields:
            fields[-1][1] += "\n" + line
        elif line:
            key, _, value = line.partition(":")
            fields.append([key, value.strip()])
    return fields


# ---- Debian 版本号比较（与 dpkg 的算法一致） ----


def _order(c):
    if c == "~":
        return -1
    if c.isdigit():
        return 0
    if c.isalpha():
        return ord(c)
    return ord(c) + 256


def _verrevcmp(a, b):
    i = j = 0
    while i < len(a) or j < len(b):
        diff = 0
        while (i < len(a) and not a[i].isdigit()) or (j < len(b) and not b[j].isdigit()):
            ac = _order(a[i]) if i < len(a) else 0
            bc = _order(b[j]) if j < len(b) else 0
            if ac != bc:
                return ac - bc
            i += 1
            j += 1
        while i < len(a) and a[i] == "0":
            i += 1
        while j < len(b) and b[j] == "0":
            j += 1
        while i < len(a) and a[i].isdigit() and j < len(b) and b[j].isdigit():
            if not diff:
                diff = ord(a[i]) - ord(b[j])
            i += 1
            j += 1
        if i < len(a) and a[i].isdigit():
            return 1
        if j < len(b) and b[j].isdigit():
            return -1
        if diff:
            return diff
    return 0


def _split(v):
    epoch, _, rest = v.rpartition(":") if ":" in v else ("0", "", v)
    upstream, _, rev = rest.rpartition("-") if "-" in rest else (rest, "", "")
    return int(epoch or 0), upstream, rev


def version_cmp(a, b):
    ea, ua, ra = _split(a)
    eb, ub, rb = _split(b)
    if ea != eb:
        return ea - eb
    return _verrevcmp(ua, ub) or _verrevcmp(ra, rb)


def cmp_key(cmp):
    class K:
        def __init__(self, v):
            self.v = v

        def __lt__(self, other):
            return cmp(self.v, other.v) < 0

    return K


def hashes(data):
    return {
        "MD5Sum": hashlib.md5(data).hexdigest(),
        "SHA1": hashlib.sha1(data).hexdigest(),
        "SHA256": hashlib.sha256(data).hexdigest(),
    }


def add_debs(repo, debs):
    pool = os.path.join(repo, POOL)
    os.makedirs(pool, exist_ok=True)
    for deb in debs:
        ctrl = dict((k, v) for k, v in parse_control(deb_control(deb)))
        if ctrl.get("Package") != "gately":
            raise ValueError(f"{deb} 不是 gately 安装包")
        if ctrl.get("Architecture") not in ARCHES:
            raise ValueError(f"{deb} 的架构 {ctrl.get('Architecture')} 不在 {ARCHES} 中")
        # 文件名中的版本去掉 epoch（冒号在部分 HTTP 服务上需要转义）
        ver = ctrl["Version"].split(":", 1)[-1]
        dest = os.path.join(pool, f"gately_{ver}_{ctrl['Architecture']}.deb")
        shutil.copyfile(deb, dest)
        print(f"已加入 {os.path.relpath(dest, repo)}")


def scan(repo):
    """扫描 pool，返回 {架构: [(版本, 相对路径, control 字段)]}。"""
    found = {a: [] for a in ARCHES}
    pool = os.path.join(repo, POOL)
    if not os.path.isdir(pool):
        return found
    for name in sorted(os.listdir(pool)):
        if not name.endswith(".deb"):
            continue
        path = os.path.join(pool, name)
        fields = parse_control(deb_control(path))
        ctrl = dict(fields)
        arch = ctrl.get("Architecture")
        if arch not in found:
            print(f"跳过未知架构的安装包 {name}", file=sys.stderr)
            continue
        found[arch].append((ctrl["Version"], os.path.relpath(path, repo).replace(os.sep, "/"), fields))
    return found


def prune(repo, found, keep):
    for arch, items in found.items():
        items.sort(key=lambda x: cmp_key(version_cmp)(x[0]), reverse=True)
        for ver, rel, _ in items[keep:]:
            os.remove(os.path.join(repo, rel))
            print(f"已删除旧版本 {rel}")
        del items[keep:]


def write_indexes(repo, found):
    dist = os.path.join(repo, "dists", SUITE)
    index_files = []
    for arch in ARCHES:
        entries = []
        for ver, rel, fields in sorted(found[arch], key=lambda x: cmp_key(version_cmp)(x[0])):
            with open(os.path.join(repo, rel), "rb") as f:
                data = f.read()
            lines = []
            for key, value in fields:
                lines.append(f"{key}: {value}")
                # Filename、Size 与校验值紧跟在 Version 之后，便于阅读
                if key == "Version":
                    lines.append(f"Filename: {rel}")
                    lines.append(f"Size: {len(data)}")
                    for hk, hv in hashes(data).items():
                        lines.append(f"{hk}: {hv}")
            entries.append("\n".join(lines) + "\n")
        packages = "\n".join(entries).encode()
        sub = f"{COMPONENT}/binary-{arch}"
        os.makedirs(os.path.join(dist, sub), exist_ok=True)
        with open(os.path.join(dist, sub, "Packages"), "wb") as f:
            f.write(packages)
        # mtime 固定为 0，内容不变时 Packages.gz 字节相同，重复发布不会改变校验值
        gz = gzip.compress(packages, mtime=0)
        with open(os.path.join(dist, sub, "Packages.gz"), "wb") as f:
            f.write(gz)
        index_files.append((f"{sub}/Packages", packages))
        index_files.append((f"{sub}/Packages.gz", gz))

    release = [
        "Origin: Gately",
        "Label: Gately",
        f"Suite: {SUITE}",
        f"Codename: {SUITE}",
        f"Date: {email.utils.formatdate(usegmt=True)}",
        f"Architectures: {' '.join(ARCHES)}",
        f"Components: {COMPONENT}",
        "Description: Gately packages (https://gately.cn)",
    ]
    for hk in ("MD5Sum", "SHA1", "SHA256"):
        release.append(f"{hk}:")
        for rel, data in index_files:
            release.append(f" {hashes(data)[hk]} {len(data):>16} {rel}")
    with open(os.path.join(dist, "Release"), "w") as f:
        f.write("\n".join(release) + "\n")
    # 旧的签名与新的 Release 不匹配，删除后由 publish.sh 重新签名
    for name in ("InRelease", "Release.gpg"):
        try:
            os.remove(os.path.join(dist, name))
        except FileNotFoundError:
            pass


def main():
    ap = argparse.ArgumentParser(description="生成 Gately 的 apt 仓库索引")
    ap.add_argument("repo")
    ap.add_argument("--add", nargs="*", default=[])
    ap.add_argument("--keep", type=int, default=3)
    args = ap.parse_args()
    if args.keep < 1:
        ap.error("--keep 至少为 1")
    add_debs(args.repo, args.add)
    found = scan(args.repo)
    prune(args.repo, found, args.keep)
    write_indexes(args.repo, found)
    for arch in ARCHES:
        vers = ", ".join(v for v, _, _ in sorted(found[arch], key=lambda x: cmp_key(version_cmp)(x[0]), reverse=True))
        print(f"{arch}: {vers or '（无）'}")


if __name__ == "__main__":
    main()
