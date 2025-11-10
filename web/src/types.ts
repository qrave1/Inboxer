export interface InboxItem {
  id: string;
  user_id: number;
  text: string;
  category: string;
  created_at: string;
  remind_at?: string;
  status: string;
}

export interface UpdateCategoryRequest {
  category: string;
}


export interface ApiError {
  error: string;
}




