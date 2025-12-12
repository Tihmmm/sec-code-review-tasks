package com.example.task4.service.impl;

import com.example.task4.model.response.FileUploadResponse;
import com.example.task4.service.FileService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.apache.commons.compress.archivers.zip.ZipArchiveEntry;
import org.apache.commons.compress.archivers.zip.ZipFile;
import org.springframework.stereotype.Service;
import org.springframework.web.multipart.MultipartFile;

import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;

import static java.nio.file.StandardCopyOption.REPLACE_EXISTING;

@Slf4j
@Service
@RequiredArgsConstructor
public class FileServiceImpl implements FileService {

    private final String baseDir = "/webfiles/";

    @Override
    public FileUploadResponse unarchiveZip(String filename, String outDir) throws IOException {
        String filepath = baseDir + filename;
        checkFilePathAllowed(filepath);
        outDir = baseDir + outDir;
        checkFilePathAllowed(outDir);

        extract(filepath, outDir);

        return new FileUploadResponse(filepath, true, "");
    }

    @Override
    public FileUploadResponse upload(MultipartFile file) throws IOException {
        String filepath = baseDir + file.getOriginalFilename();
        checkFilePathAllowed(filepath);

        try {
            File destFile = new File(filepath);
            InputStream inputStream = file.getInputStream();
            Files.copy(inputStream, destFile.toPath());
        } catch (IOException e) {
            return new FileUploadResponse(filepath, false, e.toString());
        }

        return new FileUploadResponse(filepath, true, "");
    }

    @Override
    public File download(String filename) throws IOException {
        String filepath = baseDir + filename;
        checkFilePathAllowed(filepath);

        return new File(filepath);
    }

    public static void extract(String zipPath, String dirname) throws IOException {
        Path zip = Paths.get(zipPath);
        Path outDir = Paths.get(dirname);

        try (ZipFile zf = new ZipFile(zip.toFile())) {
            var entries = zf.getEntries();
            while (entries.hasMoreElements()) {
                ZipArchiveEntry e = entries.nextElement();
                Path out = outDir.resolve(e.getName()).normalize();

                if (e.isDirectory()) {
                    if (!outDir.toFile().exists()) {
                        Files.createDirectories(out);
                    }
                    continue;
                }

                if (e.isUnixSymlink()) {
                    String target = zf.getUnixSymlink(e);
                    Files.createDirectories(out.getParent());
                    Files.deleteIfExists(out);
                    Files.createSymbolicLink(out, Paths.get(target));
                    continue;
                }

                Files.createDirectories(out.getParent());
                try (InputStream in = zf.getInputStream(e)) {
                    Files.copy(in, out, REPLACE_EXISTING);
                }
            }
        }
    }

    public void checkFilePathAllowed(String filePath) throws IOException {
        Path path = Paths.get(filePath);
        filePath = path.resolve(path).normalize().toFile().getCanonicalPath();
        if (!filePath.startsWith(baseDir)) {
            throw new IOException("File path disallowed");
        }
    }

}