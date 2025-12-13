use std::io;
use std::io::copy;
use actix_web::{post, HttpResponse, Error, web};
use actix_multipart::form::{json::Json as MPJson, tempfile::TempFile, MultipartForm};
use serde::Deserialize;
use cap_std::fs::Dir;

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
pub async fn upload_file(MultipartForm(mut form): MultipartForm<UploadForm>, upload_dir: web::Data<Dir>) -> Result<HttpResponse, Error> {
    let filename = &form.json.name;

    let mut src =form.file.file.as_file_mut();
    let mut dest = upload_dir
        .create(&filename)
        .map_err(actix_web::error::ErrorForbidden)?;

    copy(&mut src, &mut dest)
        .map_err(actix_web::error::ErrorInternalServerError)?;

    Ok(HttpResponse::Ok().body(format!("saved file to {}", filename)))
}

#[actix_web::main]
async fn main() -> io::Result<()>{
    use actix_web::{App, HttpServer};
    use cap_std::ambient_authority;

    HttpServer::new( || {
        App::new().
            app_data(web::Data::new(
                Dir::open_ambient_dir(UPLOAD_DIR, ambient_authority())
                    .expect("Failed to open upload dir")
                    .try_clone()
                    .unwrap())
            ).
            service(upload_file)
    })
    .bind(("localhost", 8080))?
    .run()
    .await
}
