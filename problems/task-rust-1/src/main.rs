use std::io;
use actix_web::{post, App, HttpResponse, HttpServer, Error};
use actix_multipart::form::{json::Json as MPJson, tempfile::TempFile, MultipartForm};
use serde::Deserialize;

#[derive(Debug, Deserialize)]
struct Metadata {
    name: String,
}

#[derive(Debug, MultipartForm)]
struct UploadForm {
    #[multipart(limit = "100MB")]
    file: TempFile,
    json: MPJson<Metadata>,

}

const UPLOAD_DIR: &str = "webfiles";

#[post("/file")]
pub async fn upload_file(MultipartForm(form): MultipartForm<UploadForm>) -> Result<HttpResponse, Error> {
    let filename = &form.json.name;
    let path = format!("{}/{}", UPLOAD_DIR, filename);

    form.file
        .file
        .persist(path)
        .map_err(actix_web::error::ErrorInternalServerError)?;

    Ok(HttpResponse::Ok().body(format!("saved file to {}.", filename)))
}

#[actix_web::main]
async fn main() -> io::Result<()>{
    HttpServer::new(|| {
        App::new().
            service(upload_file)
    }).bind(("localhost", 8080))?
        .run()
        .await
}
